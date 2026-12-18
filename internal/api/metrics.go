package api

import "net/http"

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"requests_total":   s.Requests.Load(),
		"auth_failures":    s.Auth.Failures(),
		"rate_limited":     s.Limiter.Blocked(),
		"config_reloads":   s.Cfg.ReloadCount(),
		"tasks_count":      s.Tasks.Count(),
		"notes_count":      s.Notes.Count(),
		"key_fingerprint":  s.Cfg.KeyFingerprint(),
	})
}
