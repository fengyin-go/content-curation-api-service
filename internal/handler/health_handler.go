package handler

import (
	"net/http"
	"time"

	"collection/pkg/httpx"
)

func (s *Server) registerHealthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", s.healthCheck)
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, map[string]interface{}{
		"status":    "up",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
