package main

import (
	"log"
	"net/http"

	"github.com/NixndME/kk-sandbox-app/internal/api"
	"github.com/NixndME/kk-sandbox-app/internal/config"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func NewMuxWithConfig(cfg *config.Config) http.Handler {
	tasks, err := store.NewTaskStore(cfg.DBPath())
	if err != nil {
		log.Fatalf("open task store: %v", err)
	}
	return api.NewServer(cfg, tasks).Handler()
}

func NewMux() http.Handler {
	return NewMuxWithConfig(config.Load())
}

func main() {
	cfg := config.Load()
	log.Printf("listening on %s (key_fp=%s)", cfg.Addr(), cfg.KeyFingerprint())
	log.Fatal(http.ListenAndServe(cfg.Addr(), NewMuxWithConfig(cfg)))
}
