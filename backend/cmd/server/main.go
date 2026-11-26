package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rpl-v2/internal/api"
	"rpl-v2/internal/cgna"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/rules"
	"rpl-v2/internal/storage"
)

const (
	defaultConfigDir        = "/opt/app/config/cindactas"
	defaultSeedConfigDir    = "/opt/app/default-config"
	defaultTempJobsDir      = "/tmp/rpl-jobs"
	defaultDetalhadosDir    = "/opt/app/detalhados"
	tempJobsMaxAge          = 2 * time.Hour
	tempJobsCleanupInterval = 15 * time.Minute
)

func main() {
	port := envOrDefault("PORT", "8080")
	appEnv := envOrDefault("APP_ENV", "development")
	configDir := envOrDefault("CONFIG_DIR", defaultConfigDir)
	seedDir := envOrDefault("DEFAULT_CONFIG_DIR", defaultSeedConfigDir)
	tempJobsDir := envOrDefault("TEMP_JOBS_DIR", defaultTempJobsDir)
	detalhadosDir := envOrDefault("DETALHADOS_DIR", defaultDetalhadosDir)
	cgnaURL := envOrDefault("CGNA_PORTAL_URL", cgna.DefaultPortalURL)

	seeded, err := rules.SeedConfigDir(configDir, seedDir)
	if err != nil {
		log.Fatalf("falha ao executar seed automático de configuração (%s <- %s): %v", configDir, seedDir, err)
	}
	if len(seeded) > 0 {
		log.Printf("Seed automático de configuração aplicado em %s: %s", configDir, strings.Join(seeded, ", "))
	}

	aerodromeStore, err := rules.NewAerodromeStore(configDir)
	if err != nil {
		log.Fatalf("falha ao inicializar arquivos de aeródromos (%s): %v", configDir, err)
	}

	ruleProvider, err := rules.NewJSONRuleProvider(configDir, aerodromeStore)
	if err != nil {
		log.Fatalf("falha ao carregar regras JSON (%s): %v", configDir, err)
	}
	processor := engine.NewProcessor(ruleProvider)

	fileStore, err := storage.NewFileStorage(tempJobsDir, detalhadosDir)
	if err != nil {
		log.Fatalf("falha ao inicializar diretórios de armazenamento (temp=%s, detalhados=%s): %v", tempJobsDir, detalhadosDir, err)
	}
	fileStore.StartCleanupLoop(context.Background(), tempJobsMaxAge, tempJobsCleanupInterval)

	cgnaClient := cgna.NewClient(cgnaURL)
	wikiPath := envOrDefault("WIKI_FILE", filepath.Join(configDir, "wiki.md"))
	srv := api.NewServer(processor, ruleProvider, aerodromeStore, fileStore, cgnaClient, wikiPath)

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Servidor RPL v2 iniciado na porta :%s (env=%s, config=%s, temp_jobs=%s, detalhados=%s)",
		port, appEnv, configDir, tempJobsDir, detalhadosDir)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("erro fatal no servidor HTTP: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
