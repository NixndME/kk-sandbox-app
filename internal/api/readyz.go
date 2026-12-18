package api

import "net/http"

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.Draining.Load() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ready": false, "draining": true})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":           true,
		"key_configured":  s.Cfg.APIKey() != "",
		"key_fingerprint": s.Cfg.KeyFingerprint(),
		"reload_count":    s.Cfg.ReloadCount(),
	})
}
