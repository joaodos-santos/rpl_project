package rules

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"rpl-v2/internal/domain"
)

// AerodromeFileInfo descreve o estado atual do arquivo aerodromos.txt de uma FIR.
type AerodromeFileInfo struct {
	FIR        domain.FIR `json:"fir"`
	Configured bool       `json:"configured"`
	Count      int        `json:"count"`
	UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
}

// AerodromeStore mantém em memória os conjuntos de aeródromos lidos dos arquivos externos
// config/cindactas/<fir>/aerodromos.txt, com suporte a atualização segura (hot-reload) via UI.
type AerodromeStore struct {
	baseDir string

	mu    sync.RWMutex
	sets  map[domain.FIR]map[string]struct{}
	metas map[domain.FIR]AerodromeFileInfo
}

// NewAerodromeStore carrega todos os arquivos aerodromos.txt existentes a partir de baseDir.
func NewAerodromeStore(baseDir string) (*AerodromeStore, error) {
	store := &AerodromeStore{
		baseDir: baseDir,
		sets:    make(map[domain.FIR]map[string]struct{}),
		metas:   make(map[domain.FIR]AerodromeFileInfo),
	}

	for _, info := range domain.AllCindactas() {
		path := store.FilePath(info.FIR)
		if _, err := os.Stat(path); err == nil {
			if err := store.Reload(info.FIR); err != nil {
				return nil, fmt.Errorf("erro ao carregar aeródromos de %s (%s): %w", info.FIR, path, err)
			}
		} else {
			store.metas[info.FIR] = AerodromeFileInfo{
				FIR:        info.FIR,
				Configured: false,
				Count:      0,
			}
		}
	}

	return store, nil
}

// FilePath retorna o caminho completo do aerodromos.txt para a FIR informada.
func (s *AerodromeStore) FilePath(fir domain.FIR) string {
	return filepath.Join(s.baseDir, strings.ToLower(string(fir)), "aerodromos.txt")
}

// Reload relê o arquivo aerodromos.txt do disco para a memória.
func (s *AerodromeStore) Reload(fir domain.FIR) error {
	path := s.FilePath(fir)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	stat, err := os.Stat(path)
	if err != nil {
		return err
	}

	codes, err := parseAerodromes(data)
	if err != nil {
		return err
	}

	modTime := stat.ModTime().UTC()
	s.mu.Lock()
	s.sets[fir] = codes
	s.metas[fir] = AerodromeFileInfo{
		FIR:        fir,
		Configured: true,
		Count:      len(codes),
		UpdatedAt:  &modTime,
	}
	s.mu.Unlock()
	return nil
}

// Replace valida o conteúdo enviado pelo usuário, substitui o arquivo aerodromos.txt no disco
// (de forma atômica) e atualiza imediatamente o cache em memória.
func (s *AerodromeStore) Replace(fir domain.FIR, rawContent []byte) (AerodromeFileInfo, error) {
	codes, err := parseAerodromes(rawContent)
	if err != nil {
		return AerodromeFileInfo{}, err
	}

	// Normaliza o arquivo salvo (ordenado, um código ICAO por linha, sem linhas em branco).
	sorted := make([]string, 0, len(codes))
	for code := range codes {
		sorted = append(sorted, code)
	}
	sort.Strings(sorted)
	normalized := strings.Join(sorted, "\n") + "\n"

	targetPath := s.FilePath(fir)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return AerodromeFileInfo{}, fmt.Errorf("erro ao criar diretório de configuração: %w", err)
	}

	// Escrita atômica via arquivo temporário no mesmo diretório.
	tmpFile, err := os.CreateTemp(filepath.Dir(targetPath), "aerodromos-*.tmp")
	if err != nil {
		return AerodromeFileInfo{}, fmt.Errorf("erro ao criar arquivo temporário: %w", err)
	}
	tmpPath := tmpFile.Name()

	if _, err := tmpFile.WriteString(normalized); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return AerodromeFileInfo{}, fmt.Errorf("erro ao gravar aerodromos.txt: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return AerodromeFileInfo{}, fmt.Errorf("erro ao fechar arquivo temporário: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		os.Remove(tmpPath)
		return AerodromeFileInfo{}, fmt.Errorf("erro ao ajustar permissões de aerodromos.txt: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		os.Remove(tmpPath)
		return AerodromeFileInfo{}, fmt.Errorf("erro ao substituir aerodromos.txt: %w", err)
	}

	now := time.Now().UTC()
	meta := AerodromeFileInfo{
		FIR:        fir,
		Configured: true,
		Count:      len(codes),
		UpdatedAt:  &now,
	}

	s.mu.Lock()
	s.sets[fir] = codes
	s.metas[fir] = meta
	s.mu.Unlock()

	return meta, nil
}

// IsConfigured informa de forma segura se a FIR possui uma lista de aeródromos carregada e não vazia.
func (s *AerodromeStore) IsConfigured(fir domain.FIR) bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	set := s.sets[fir]
	configured := len(set) > 0
	s.mu.RUnlock()
	return configured
}

// Contains verifica em O(1) se o indicativo ICAO pertence ao arquivo aerodromos.txt da FIR.
func (s *AerodromeStore) Contains(fir domain.FIR, icao string) bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	set := s.sets[fir]
	_, ok := set[strings.ToUpper(strings.TrimSpace(icao))]
	s.mu.RUnlock()
	return ok
}

// Info retorna metadados do arquivo de aeródromos de uma FIR.
func (s *AerodromeStore) Info(fir domain.FIR) AerodromeFileInfo {
	s.mu.RLock()
	meta, ok := s.metas[fir]
	s.mu.RUnlock()
	if !ok {
		return AerodromeFileInfo{FIR: fir, Configured: false}
	}
	return meta
}

// ReadRaw retorna o conteúdo atual do arquivo aerodromos.txt da FIR no disco.
func (s *AerodromeStore) ReadRaw(fir domain.FIR) ([]byte, error) {
	return os.ReadFile(s.FilePath(fir))
}

func parseAerodromes(data []byte) (map[string]struct{}, error) {
	codes := make(map[string]struct{})
	scanner := bufio.NewScanner(bytes.NewReader(data))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		code := strings.ToUpper(strings.TrimSpace(scanner.Text()))
		if code == "" {
			continue
		}
		if !isValidICAO(code) {
			return nil, fmt.Errorf("código de aeródromo inválido na linha %d: %q (esperado código ICAO de 4 caracteres alfanuméricos)", lineNum, code)
		}
		codes[code] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler lista de aeródromos: %w", err)
	}
	if len(codes) == 0 {
		return nil, fmt.Errorf("arquivo aerodromos.txt não contém nenhum código de aeródromo válido")
	}
	return codes, nil
}

func isValidICAO(s string) bool {
	if len(s) != 4 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isLetter := c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit {
			return false
		}
	}
	return true
}
