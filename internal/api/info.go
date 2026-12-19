package api

import (
	"net/http"
)

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"service": "kk-sandbox-app", "version": ServiceVersion, "requests": s.Requests.Load()})
}
