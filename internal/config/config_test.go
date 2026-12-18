package config

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLoadAndReloadEnvFile(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "secrets.env")
	if err := os.WriteFile(envPath, []byte("APP_API_KEY=secret-v1\nLOG_LEVEL=debug\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KEYKAAV_ENV_FILE", envPath)
	cfg := Load()
	if cfg.APIKey() != "secret-v1" {
		t.Fatalf("got key %q, want secret-v1", cfg.APIKey())
	}
	fp1 := cfg.KeyFingerprint()
	if fp1 == "" || fp1 == "unset" || fp1 == "secret-v1" {
		t.Fatalf("bad fingerprint %q", fp1)
	}
	if err := os.WriteFile(envPath, []byte("APP_API_KEY=secret-v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if cfg.APIKey() != "secret-v2" {
		t.Fatalf("after reload got %q, want secret-v2", cfg.APIKey())
	}
	if cfg.KeyFingerprint() == fp1 {
		t.Fatalf("fingerprint did not change on rotation")
	}
	if cfg.ReloadCount() < 2 {
		t.Fatalf("expected reload count >= 2, got %d", cfg.ReloadCount())
	}
}

func TestConcurrentConfigReadsAndReloads(t *testing.T) {
	cfg := Load()
	cfg.SetAPIKey("initial")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = cfg.APIKey()
				_ = cfg.KeyFingerprint()
			}
		}()
	}
	for j := 0; j < 50; j++ {
		cfg.SetAPIKey("rotated")
	}
	wg.Wait()
}
