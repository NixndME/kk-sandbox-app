package api

import (
	"net/http"
	"sync/atomic"
	"time"

	"github.com/NixndME/kk-sandbox-app/internal/auth"
	"github.com/NixndME/kk-sandbox-app/internal/config"
	"github.com/NixndME/kk-sandbox-app/internal/middleware"
	"github.com/NixndME/kk-sandbox-app/internal/notes"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

// Server wires all HTTP endpoints for kk-sandbox-app.
type Server struct {
	Cfg      *config.Config
	Tasks    *store.TaskStore
	Notes    *notes.Store
	Auth     *auth.Guard
	Limiter  *middleware.RateLimiter
	Draining atomic.Bool
	Requests atomic.Int64
}

func NewServer(cfg *config.Config, tasks *store.TaskStore) *Server {
	return &Server{
		Cfg:     cfg,
		Tasks:   tasks,
		Notes:   notes.NewStore(),
		Auth:    auth.NewGuard(cfg),
		Limiter: middleware.NewRateLimiter(50, 100),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /greet", s.handleGreet)
	mux.HandleFunc("GET /version", s.handleVersion)
	mux.HandleFunc("GET /status", s.handleStatus)
	mux.HandleFunc("GET /readyz", s.handleReadyz)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	s.registerAPIRoutes(mux)
	base := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Requests.Add(1)
		mux.ServeHTTP(w, r)
	})
	return middleware.RequestID(middleware.SecurityHeaders("")(middleware.RequestLogger(nil)(s.Limiter.Wrap(base))))
}

func (s *Server) registerAPIRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/tasks", s.Auth.Require(http.HandlerFunc(s.handleListTasks)))
	mux.Handle("POST /api/tasks", s.Auth.Require(http.HandlerFunc(s.handleCreateTask)))
	mux.Handle("POST /api/tasks/batch", s.Auth.Require(http.HandlerFunc(s.handleBatchCreateTasks)))
	mux.Handle("GET /api/tasks/{id}", s.Auth.Require(http.HandlerFunc(s.handleGetTask)))
	mux.Handle("PUT /api/tasks/{id}", s.Auth.Require(http.HandlerFunc(s.handleUpdateTask)))
	mux.Handle("DELETE /api/tasks/{id}", s.Auth.Require(http.HandlerFunc(s.handleDeleteTask)))
	mux.Handle("GET /api/notes", s.Auth.Require(http.HandlerFunc(s.handleListNotes)))
	mux.Handle("POST /api/notes", s.Auth.Require(http.HandlerFunc(s.handleCreateNote)))
	mux.Handle("GET /api/notes/{id}", s.Auth.Require(http.HandlerFunc(s.handleGetNote)))
	mux.Handle("PUT /api/notes/{id}", s.Auth.Require(http.HandlerFunc(s.handleUpdateNote)))
	mux.Handle("DELETE /api/notes/{id}", s.Auth.Require(http.HandlerFunc(s.handleDeleteNote)))
	mux.Handle("GET /api/search", s.Auth.Require(http.HandlerFunc(s.handleSearch)))
	mux.Handle("GET /api/export", s.Auth.Require(http.HandlerFunc(s.handleExport)))
	mux.Handle("GET /api/stats", s.Auth.Require(http.HandlerFunc(s.handleStats)))
	mux.Handle("GET /api/priorities", s.Auth.Require(http.HandlerFunc(s.handlePriorities)))
	mux.Handle("GET /api/ping", s.Auth.Require(http.HandlerFunc(s.handlePing)))
	mux.Handle("GET /api/tasks/owners", s.Auth.Require(http.HandlerFunc(s.handleTaskOwners)))
	mux.Handle("GET /api/info", s.Auth.Require(http.HandlerFunc(s.handleInfo)))
	mux.Handle("GET /api/notes/summary", s.Auth.Require(http.HandlerFunc(s.handleNotesSummary)))
}
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "kk-sandbox-app",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleGreet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "world"
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Hello, " + name + "!"})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": ServiceVersion, "service": "kk-sandbox-app"})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":           !s.Draining.Load(),
		"uptime_seconds":  s.Cfg.UptimeSeconds(),
		"reload_count":    s.Cfg.ReloadCount(),
		"key_fingerprint": s.Cfg.KeyFingerprint(),
	})
}
