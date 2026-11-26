package api

import "net/http"

// Routes registra todas as rotas HTTP da API usando o roteador nativo do Go 1.22+.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/cgna-status", s.handleCGNAStatus)
	mux.HandleFunc("GET /api/v1/wiki", s.handleGetWiki)
	mux.HandleFunc("GET /api/v1/cindactas", s.handleListCindactas)

	mux.HandleFunc("GET /api/v1/cindactas/{fir}/rules", s.handleGetRules)

	mux.HandleFunc("POST /api/v1/cindactas/{fir}/validate", s.handleValidateRPL)
	mux.HandleFunc("POST /api/v1/cindactas/{fir}/process", s.handleProcessRPL)

	mux.HandleFunc("GET /api/v1/cindactas/{fir}/aerodromes", s.handleGetAerodromes)
	mux.HandleFunc("GET /api/v1/cindactas/{fir}/aerodromes/download", s.handleDownloadAerodromes)
	mux.HandleFunc("POST /api/v1/cindactas/{fir}/aerodromes", s.handleReplaceAerodromes)

	mux.HandleFunc("GET /api/v1/jobs/{jobId}/files/{kind}", s.handleDownloadJobFile)

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
