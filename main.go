package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/NixndME/kk-sandbox-app/internal/config"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Time    string `json:"time"`
}

type GreetingResponse struct {
	Message string `json:"message"`
}

type VersionResponse struct {
	Version string `json:"version"`
	Service string `json:"service"`
}

type StatusResponse struct {
	Ready          bool   `json:"ready"`
	UptimeSeconds  int64  `json:"uptime_seconds"`
	ReloadCount    int64  `json:"reload_count"`
	KeyFingerprint string `json:"key_fingerprint"`
}

func NewMuxWithConfig(cfg *config.Config) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Sandbox-Team", "core")
		_ = json.NewEncoder(w).Encode(HealthResponse{
			Status:  "ok",
			Service: "kk-sandbox-app",
			Time:    time.Now().UTC().Format(time.RFC3339),
		})
	})
	mux.HandleFunc("GET /greet", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "world"
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Sandbox-Team", "core")
		_ = json.NewEncoder(w).Encode(GreetingResponse{
			Message: "Hello, " + name + "!",
		})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Sandbox-Team", "core")
		_ = json.NewEncoder(w).Encode(VersionResponse{
			Version: "1.0.0",
			Service: "kk-sandbox-app",
		})
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Sandbox-Team", "core")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(StatusResponse{
			Ready:          true,
			UptimeSeconds:  cfg.UptimeSeconds(),
			ReloadCount:    cfg.ReloadCount(),
			KeyFingerprint: cfg.KeyFingerprint(),
		})
	})
	return mux
}

func NewMux() *http.ServeMux {
	return NewMuxWithConfig(config.Load())
}

func main() {
	cfg := config.Load()
	log.Printf("listening on %s (key_fp=%s)", cfg.Addr(), cfg.KeyFingerprint())
	log.Fatal(http.ListenAndServe(cfg.Addr(), NewMuxWithConfig(cfg)))
}
