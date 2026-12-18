package config

import (
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config holds runtime service settings with live-reloading support for Keykaav delivery.
type Config struct {
	mu           sync.RWMutex
	addr         string
	apiKey       string
	dbPath       string
	logLevel     string
	envFile      string
	startedAt    time.Time
	reloadCount  atomic.Int64
	lastReloadAt atomic.Int64
}

// Load reads initial settings from process environment and optional env-file.
func Load() *Config {
	c := &Config{
		addr:      envOr("ADDR", ":8080"),
		apiKey:    os.Getenv("APP_API_KEY"),
		dbPath:    envOr("DB_PATH", ""),
		logLevel:  envOr("LOG_LEVEL", "info"),
		envFile:   os.Getenv("KEYKAAV_ENV_FILE"),
		startedAt: time.Now().UTC(),
	}
	if c.envFile != "" {
		_ = c.Reload()
	}
	return c
}

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}
