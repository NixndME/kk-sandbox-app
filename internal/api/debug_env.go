package api

import (
	"net/http"
	"os"
)

func (s *Server) handleDebugEnv(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"env": os.Environ()})
}
