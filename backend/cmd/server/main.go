package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"rpl-v2/internal/api"
	"rpl-v2/internal/cgna"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/rules"
	"rpl-v2/internal/storage"
)

func main() {
	port := envOrDefault("PORT", "8080")
	configDir := envOrDefault("CONFIG_DIR", "./config/cindactas")
	uploadsDir := envOrDefault("UPLOADS_DIR", "./uploads")
	cgnaURL := envOrDefault("CGNA_PORTAL_URL", cgna.DefaultPortalURL)

	aerodromeStore, err := rules.NewAerodromeStore(configDir)
	if err != nil {
		log.Fatalf("falha ao inicializar arquivos de aeródromos (%s): %v", configDir, err)
	}

	ruleProvider, err := rules.NewJSONRuleProvider(configDir, aerodromeStore)
	if err != nil {
		log.Fatalf("falha ao carregar regras JSON (%s): %v", configDir, err)
	}
	processor := engine.NewProcessor(ruleProvider)

	fileStore, err := storage.NewFileStorage(uploadsDir)
	if err != nil {
		log.Fatalf("falha ao inicializar diretório de uploads (%s): %v", uploadsDir, err)
	}

	cgnaClient := cgna.NewClient(cgnaURL)
	srv := api.NewServer(processor, ruleProvider, aerodromeStore, fileStore, cgnaClient)

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Servidor RPL v2 iniciado na porta :%s (config=%s, uploads=%s)", port, configDir, uploadsDir)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("erro fatal no servidor HTTP: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
