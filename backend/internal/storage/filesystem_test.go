package storage_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/storage"
)

func TestFileStorageSeparatesTempAndPersistentDetalhado(t *testing.T) {
	tempDir := filepath.Join(t.TempDir(), "temp-jobs")
	detDir := filepath.Join(t.TempDir(), "detalhados")

	fs, err := storage.NewFileStorage(tempDir, detDir)
	if err != nil {
		t.Fatalf("NewFileStorage falhou: %v", err)
	}

	// Confirma criação automática das 4 subpastas de FIR.
	for _, fir := range []string{"SBBS", "SBCW", "SBRE", "SBAZ"} {
		info, err := os.Stat(filepath.Join(detDir, fir))
		if err != nil || !info.IsDir() {
			t.Errorf("subpasta persistente %s não foi criada: err=%v", fir, err)
		}
	}

	res := &domain.ProcessResult{
		Info:              domain.InfoSummary{FIR: domain.FIRSBRE, Date: "26/11/26"},
		CorrectedContent:  "CORR_CONTENT",
		RemovedContent:    "REMV_CONTENT",
		StatisticsContent: "STAT_CONTENT",
		DetailedContent:   "DET_CONTENT",
		InfoContent:       "INFO_CONTENT",
	}

	meta, err := fs.SaveJob("RPL_RVSM_SBRE_20261123.txt", []byte("ORIG"), res)
	if err != nil {
		t.Fatalf("SaveJob falhou: %v", err)
	}

	// 1. Todos os 4 arquivos devem estar disponíveis no diretório temporário para download imediato.
	for _, kind := range []storage.FileKind{
		storage.FileCorrigido,
		storage.FileRemovidos,
		storage.FileEstatistica,
		storage.FileDetalhado,
	} {
		path, name, err := fs.ResolveJobFile(meta.JobID, kind)
		if err != nil {
			t.Fatalf("ResolveJobFile(%s) falhou: %v", kind, err)
		}
		if name == "" || path == "" {
			t.Fatalf("caminho ou nome vazio para %s", kind)
		}
	}

	// 2. No diretório persistente (detalhados/SBRE), deve existir EXCLUSIVAMENTE o arquivo *_DETALHADO.txt.
	entries, err := os.ReadDir(filepath.Join(detDir, "SBRE"))
	if err != nil {
		t.Fatalf("erro ao ler detalhados/SBRE: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "RPL_RVSM_SBRE_20261123_DETALHADO.txt" {
		t.Fatalf("esperava exclusivamente 1 arquivo *_DETALHADO.txt em detalhados/SBRE, obtido: %+v", entries)
	}
	data, err := os.ReadFile(filepath.Join(detDir, "SBRE", entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "DET_CONTENT" {
		t.Errorf("conteúdo persistido inesperado: %q", string(data))
	}
}

func TestCleanupExpiredJobsRemovesOnlyOldJobs(t *testing.T) {
	tempDir := filepath.Join(t.TempDir(), "temp-jobs")
	detDir := filepath.Join(t.TempDir(), "detalhados")

	fs, err := storage.NewFileStorage(tempDir, detDir)
	if err != nil {
		t.Fatal(err)
	}

	res := &domain.ProcessResult{
		Info:              domain.InfoSummary{FIR: domain.FIRSBBS},
		CorrectedContent:  "C",
		RemovedContent:    "R",
		StatisticsContent: "S",
		DetailedContent:   "D",
	}

	oldJob, err := fs.SaveJob("RPL_ANTIGO.txt", []byte("A"), res)
	if err != nil {
		t.Fatal(err)
	}
	newJob, err := fs.SaveJob("RPL_RECENTE.txt", []byte("B"), res)
	if err != nil {
		t.Fatal(err)
	}

	// Altera o CreatedAt do meta.json do job antigo para 3 horas atrás.
	oldMetaPath := filepath.Join(tempDir, oldJob.JobID, "meta.json")
	oldJob.CreatedAt = time.Now().UTC().Add(-3 * time.Hour)
	b, _ := json.MarshalIndent(oldJob, "", "  ")
	if err := os.WriteFile(oldMetaPath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	removed, err := fs.CleanupExpiredJobs(2 * time.Hour)
	if err != nil {
		t.Fatalf("CleanupExpiredJobs falhou: %v", err)
	}
	if removed != 1 {
		t.Fatalf("esperava remover exatamente 1 job expirado, removeu %d", removed)
	}

	// Job antigo não deve mais existir; job recente deve continuar disponível; detalhado persistente permanece intacto!
	if _, _, err := fs.ResolveJobFile(oldJob.JobID, storage.FileCorrigido); err == nil {
		t.Errorf("job expirado ainda está acessível após limpeza")
	}
	if _, _, err := fs.ResolveJobFile(newJob.JobID, storage.FileCorrigido); err != nil {
		t.Errorf("job recente não deveria ter sido removido: %v", err)
	}
	if _, err := os.Stat(filepath.Join(detDir, "SBBS", "RPL_ANTIGO_DETALHADO.txt")); err != nil {
		t.Errorf("detalhado persistente do job expirado deve permanecer intacto: %v", err)
	}
}
