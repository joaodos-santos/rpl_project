package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

// JobMeta armazena os nomes dos arquivos gerados para um processamento específico.
type JobMeta struct {
	JobID     string              `json:"jobId"`
	FIR       domain.FIR          `json:"fir"`
	BaseName  string              `json:"baseName"`
	CreatedAt time.Time           `json:"createdAt"`
	Files     map[FileKind]string `json:"files"`
}

// FileStorage gerencia a persistência segura de jobs processados e relatórios de erro.
type FileStorage struct {
	baseDir string
}

// NewFileStorage inicializa o diretório raiz de uploads.
func NewFileStorage(baseDir string) (*FileStorage, error) {
	if err := os.MkdirAll(filepath.Join(baseDir, "jobs"), 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório de jobs: %w", err)
	}
	return &FileStorage{baseDir: baseDir}, nil
}

// SaveJob grava o arquivo original, os 4 arquivos de saída e o _INFO.txt em um diretório isolado por JobID.
func (s *FileStorage) SaveJob(originalFilename string, originalContent []byte, res *domain.ProcessResult) (*JobMeta, error) {
	jobID, err := newJobID()
	if err != nil {
		return nil, err
	}

	baseName := sanitizeBaseName(originalFilename)
	jobDir := filepath.Join(s.baseDir, "jobs", jobID)
	if err := os.MkdirAll(jobDir, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório do job: %w", err)
	}

	fileMap := map[FileKind]string{
		FileCorrigido:   baseName + "_CORRIGIDO.txt",
		FileRemovidos:   baseName + "_REMOVIDOS.txt",
		FileEstatistica: baseName + "_ESTATISTICA.txt",
		FileDetalhado:   baseName + "_DETALHADO.txt",
	}

	writes := map[string][]byte{
		baseName + ".txt":            originalContent,
		fileMap[FileCorrigido]:       []byte(res.CorrectedContent),
		fileMap[FileRemovidos]:       []byte(res.RemovedContent),
		fileMap[FileEstatistica]:     []byte(res.StatisticsContent),
		fileMap[FileDetalhado]:       []byte(res.DetailedContent),
		baseName + "_INFO.txt":       []byte(res.InfoContent),
	}

	for name, content := range writes {
		if err := os.WriteFile(filepath.Join(jobDir, name), content, 0o644); err != nil {
			return nil, fmt.Errorf("erro ao gravar %s: %w", name, err)
		}
	}

	meta := &JobMeta{
		JobID:     jobID,
		FIR:       res.Info.FIR,
		BaseName:  baseName,
		CreatedAt: time.Now().UTC(),
		Files:     fileMap,
	}

	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(jobDir, "meta.json"), metaBytes, 0o644); err != nil {
		return nil, fmt.Errorf("erro ao gravar meta.json: %w", err)
	}

	return meta, nil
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

	jobDir := filepath.Join(s.baseDir, "jobs", jobID)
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
