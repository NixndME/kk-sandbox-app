package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NixndME/kk-sandbox-app/internal/api"
	"github.com/NixndME/kk-sandbox-app/internal/config"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func NewServerWithConfig(cfg *config.Config) *api.Server {
	tasks, err := store.NewTaskStore(cfg.DBPath())
	if err != nil {
		log.Fatalf("open task store: %v", err)
	}
	return api.NewServer(cfg, tasks)
}

func NewMuxWithConfig(cfg *config.Config) http.Handler {
	return NewServerWithConfig(cfg).Handler()
}

func NewMux() http.Handler {
	return NewMuxWithConfig(config.Load())
}

func main() {
	cfg := config.Load()
	srv := NewServerWithConfig(cfg)
	httpSrv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Handle live SIGHUP config reload from Keykaav runtime delivery (keykaav run --watch --signal HUP)
	hup := make(chan os.Signal, 2)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			if err := cfg.Reload(); err != nil {
				log.Printf("config reload failed: %v", err)
			} else {
				log.Printf("config reloaded (count=%d key_fp=%s)", cfg.ReloadCount(), cfg.KeyFingerprint())
			}
		}
	}()

	// Graceful shutdown on SIGINT / SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		log.Printf("shutting down gracefully...")
		srv.Draining.Store(true)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	log.Printf("listening on %s (key_fp=%s)", cfg.Addr(), cfg.KeyFingerprint())
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
