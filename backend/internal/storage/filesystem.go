package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"rpl-v2/internal/domain"
)

var (
	ErrFileNotFound = errors.New("arquivo não encontrado")
	jobIDRe         = regexp.MustCompile(`^[a-f0-9]{24}$`)
	unsafeNameRe    = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
)

// FileKind identifica um dos 4 arquivos de saída disponíveis para download.
type FileKind string

const (
	FileCorrigido   FileKind = "corrigido"
	FileRemovidos   FileKind = "removidos"
	FileEstatistica FileKind = "estatistica"
	FileDetalhado   FileKind = "detalhado"
)

// RuleImpact armazena o impacto resumido de uma regra em um processamento específico.
type RuleImpact struct {
	RuleID         string         `json:"ruleId"`
	Count          int            `json:"count"`
	Callsigns      []string       `json:"callsigns"`
	CallsignCounts map[string]int `json:"callsignCounts,omitempty"`
}

// JobMeta armazena os nomes dos arquivos gerados para um processamento específico.
type JobMeta struct {
	JobID       string                `json:"jobId"`
	FIR         domain.FIR            `json:"fir"`
	BaseName    string                `json:"baseName"`
	CreatedAt   time.Time             `json:"createdAt"`
	Files       map[FileKind]string   `json:"files"`
	RuleImpacts map[string]RuleImpact `json:"ruleImpacts,omitempty"`
}

// FileStorage gerencia o armazenamento separado entre:
//   - tempJobsDir: diretório temporário para download imediato dos 4 arquivos gerados (com expiração automática)
//   - detalhadosDir: diretório persistente contendo exclusivamente *_DETALHADO.txt organizado por FIR
type FileStorage struct {
	tempJobsDir   string
	detalhadosDir string
}

// NewFileStorage inicializa o diretório temporário de jobs e a árvore persistente de detalhados por FIR.
func NewFileStorage(tempJobsDir, detalhadosDir string) (*FileStorage, error) {
	if strings.TrimSpace(tempJobsDir) == "" {
		return nil, fmt.Errorf("tempJobsDir não pode ser vazio")
	}
	if strings.TrimSpace(detalhadosDir) == "" {
		return nil, fmt.Errorf("detalhadosDir não pode ser vazio")
	}

	if err := os.MkdirAll(tempJobsDir, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório temporário de jobs (%s): %w", tempJobsDir, err)
	}
	if err := os.MkdirAll(detalhadosDir, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório persistente de detalhados (%s): %w", detalhadosDir, err)
	}

	for _, info := range domain.AllCindactas() {
		firDir := filepath.Join(detalhadosDir, string(info.FIR))
		if err := os.MkdirAll(firDir, 0o755); err != nil {
			return nil, fmt.Errorf("erro ao criar subpasta de detalhados para %s: %w", info.FIR, err)
		}
	}

	return &FileStorage{
		tempJobsDir:   tempJobsDir,
		detalhadosDir: detalhadosDir,
	}, nil
}

// SaveJob grava os 4 arquivos gerados no diretório temporário (para download imediato)
// e persiste exclusivamente o arquivo *_DETALHADO.txt na subpasta da FIR em detalhadosDir.
func (s *FileStorage) SaveJob(originalFilename string, originalContent []byte, res *domain.ProcessResult) (*JobMeta, error) {
	jobID, err := newJobID()
	if err != nil {
		return nil, err
	}

	baseName := sanitizeBaseName(originalFilename)
	jobDir := filepath.Join(s.tempJobsDir, jobID)
	if err := os.MkdirAll(jobDir, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório do job: %w", err)
	}

	fileMap := map[FileKind]string{
		FileCorrigido:   baseName + "_CORRIGIDO.txt",
		FileRemovidos:   baseName + "_REMOVIDOS.txt",
		FileEstatistica: baseName + "_ESTATISTICA.txt",
		FileDetalhado:   baseName + "_DETALHADO.txt",
	}

	tempWrites := map[string][]byte{
		fileMap[FileCorrigido]:   []byte(res.CorrectedContent),
		fileMap[FileRemovidos]:   []byte(res.RemovedContent),
		fileMap[FileEstatistica]: []byte(res.StatisticsContent),
		fileMap[FileDetalhado]:   []byte(res.DetailedContent),
	}

	for name, content := range tempWrites {
		if err := os.WriteFile(filepath.Join(jobDir, name), content, 0o644); err != nil {
			return nil, fmt.Errorf("erro ao gravar %s: %w", name, err)
		}
	}

	meta := &JobMeta{
		JobID:       jobID,
		FIR:         res.Info.FIR,
		BaseName:    baseName,
		CreatedAt:   time.Now().UTC(),
		Files:       fileMap,
		RuleImpacts: buildRuleImpacts(res),
	}

	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(jobDir, "meta.json"), metaBytes, 0o644); err != nil {
		return nil, fmt.Errorf("erro ao gravar meta.json: %w", err)
	}

	// Persiste exclusivamente o arquivo *_DETALHADO.txt na subpasta da FIR correspondente.
	firSubdir := strings.ToUpper(strings.TrimSpace(string(res.Info.FIR)))
	if firSubdir == "" {
		firSubdir = "OUTROS"
	}
	persistentDir := filepath.Join(s.detalhadosDir, firSubdir)
	if err := os.MkdirAll(persistentDir, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar subpasta de detalhados (%s): %w", persistentDir, err)
	}
	persistentPath := filepath.Join(persistentDir, fileMap[FileDetalhado])
	if err := os.WriteFile(persistentPath, []byte(res.DetailedContent), 0o644); err != nil {
		return nil, fmt.Errorf("erro ao persistir arquivo detalhado (%s): %w", persistentPath, err)
	}

	return meta, nil
}

// LoadJobMeta carrega os metadados (incluindo impactos por regra) de um job temporário válido.
func (s *FileStorage) LoadJobMeta(jobID string) (*JobMeta, error) {
	if !jobIDRe.MatchString(jobID) {
		return nil, ErrFileNotFound
	}
	metaBytes, err := os.ReadFile(filepath.Join(s.tempJobsDir, jobID, "meta.json"))
	if err != nil {
		return nil, ErrFileNotFound
	}
	var meta JobMeta
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return nil, ErrFileNotFound
	}
	return &meta, nil
}

// ResolveJobFile resolve com segurança o caminho físico e o nome de download de um arquivo gerado.
func (s *FileStorage) ResolveJobFile(jobID string, kind FileKind) (fullPath string, downloadName string, err error) {
	if !jobIDRe.MatchString(jobID) {
		return "", "", ErrFileNotFound
	}
	switch kind {
	case FileCorrigido, FileRemovidos, FileEstatistica, FileDetalhado:
	default:
		return "", "", ErrFileNotFound
	}

	jobDir := filepath.Join(s.tempJobsDir, jobID)
	metaBytes, err := os.ReadFile(filepath.Join(jobDir, "meta.json"))
	if err != nil {
		return "", "", ErrFileNotFound
	}

	var meta JobMeta
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return "", "", ErrFileNotFound
	}

	name, ok := meta.Files[kind]
	if !ok || name == "" {
		return "", "", ErrFileNotFound
	}

	cleanName := filepath.Base(name)
	fullPath = filepath.Join(jobDir, cleanName)
	if _, err := os.Stat(fullPath); err != nil {
		return "", "", ErrFileNotFound
	}

	return fullPath, cleanName, nil
}

// CleanupExpiredJobs remove do diretório temporário todos os jobs criados há mais tempo que maxAge.
func (s *FileStorage) CleanupExpiredJobs(maxAge time.Duration) (int, error) {
	entries, err := os.ReadDir(s.tempJobsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}

	cutoff := time.Now().UTC().Add(-maxAge)
	removed := 0

	for _, entry := range entries {
		if !entry.IsDir() || !jobIDRe.MatchString(entry.Name()) {
			continue
		}
		jobDir := filepath.Join(s.tempJobsDir, entry.Name())
		createdAt := s.resolveJobTimestamp(jobDir, entry)
		if createdAt.Before(cutoff) {
			if err := os.RemoveAll(jobDir); err != nil {
				log.Printf("aviso: falha ao remover job temporário expirado %s: %v", jobDir, err)
				continue
			}
			removed++
		}
	}

	return removed, nil
}

// StartCleanupLoop inicia uma goroutine em segundo plano que remove periodicamente jobs temporários expirados.
func (s *FileStorage) StartCleanupLoop(ctx context.Context, maxAge, interval time.Duration) {
	if maxAge <= 0 {
		maxAge = 2 * time.Hour
	}
	if interval <= 0 {
		interval = 15 * time.Minute
	}

	runCleanup := func() {
		removed, err := s.CleanupExpiredJobs(maxAge)
		if err != nil {
			log.Printf("aviso: erro na limpeza de jobs temporários (%s): %v", s.tempJobsDir, err)
			return
		}
		if removed > 0 {
			log.Printf("Limpeza automática: %d job(s) temporário(s) expirado(s) removido(s) de %s", removed, s.tempJobsDir)
		}
	}

	runCleanup()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runCleanup()
			}
		}
	}()
}

func (s *FileStorage) resolveJobTimestamp(jobDir string, entry os.DirEntry) time.Time {
	if metaBytes, err := os.ReadFile(filepath.Join(jobDir, "meta.json")); err == nil {
		var meta JobMeta
		if json.Unmarshal(metaBytes, &meta) == nil && !meta.CreatedAt.IsZero() {
			return meta.CreatedAt.UTC()
		}
	}
	if info, err := entry.Info(); err == nil {
		return info.ModTime().UTC()
	}
	return time.Now().UTC()
}

func buildRuleImpacts(res *domain.ProcessResult) map[string]RuleImpact {
	if res == nil {
		return nil
	}
	impacts := make(map[string]RuleImpact, len(res.ExclusionStats)+len(res.ModificationStats))
	addStats := func(stats []domain.RuleStat) {
		for _, st := range stats {
			callsigns := make([]string, 0, len(st.CallsignCounts))
			countsCopy := make(map[string]int, len(st.CallsignCounts))
			for cs, qty := range st.CallsignCounts {
				callsigns = append(callsigns, cs)
				countsCopy[cs] = qty
			}
			sort.Strings(callsigns)
			impacts[st.Rule.ID] = RuleImpact{
				RuleID:         st.Rule.ID,
				Count:          st.Count,
				Callsigns:      callsigns,
				CallsignCounts: countsCopy,
			}
		}
	}
	addStats(res.ExclusionStats)
	addStats(res.ModificationStats)
	return impacts
}

func newJobID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func sanitizeBaseName(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	lower := strings.ToLower(base)
	if strings.HasSuffix(lower, ".txt") {
		base = base[:len(base)-4]
	}
	base = unsafeNameRe.ReplaceAllString(base, "_")
	base = strings.Trim(base, "._-")
	if base == "" {
		return "RPL"
	}
	return base
}
