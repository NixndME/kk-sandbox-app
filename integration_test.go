package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/config"
)

func TestEndToEndZeroDowntimeSecretRotation(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "delivered.env")
	if err := os.WriteFile(envPath, []byte("APP_API_KEY=delivered-v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KEYKAAV_ENV_FILE", envPath)
	cfg := config.Load()
	srv := NewServerWithConfig(cfg)
	h := srv.Handler()

	// 1. Create task using v1 key
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"Verify rotation","priority":"high"}`))
	req.Header.Set("Authorization", "Bearer delivered-v1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create with v1 = %d, want 201", rec.Code)
	}

	// 2. Simulate Keykaav Blast Radius rotating app-api-key v1 -> v2 and sending SIGHUP reload
	if err := os.WriteFile(envPath, []byte("APP_API_KEY=delivered-v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Reload(); err != nil {
		t.Fatal(err)
	}

	// 3. Old v1 key MUST immediately fail 401
	reqOld := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	reqOld.Header.Set("Authorization", "Bearer delivered-v1")
	recOld := httptest.NewRecorder()
	h.ServeHTTP(recOld, reqOld)
	if recOld.Code != http.StatusUnauthorized {
		t.Fatalf("old v1 key = %d, want 401", recOld.Code)
	}

	// 4. New v2 key succeeds immediately AND preserves existing task data!
	reqNew := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	reqNew.Header.Set("Authorization", "Bearer delivered-v2")
	recNew := httptest.NewRecorder()
	h.ServeHTTP(recNew, reqNew)
	if recNew.Code != http.StatusOK {
		t.Fatalf("new v2 key = %d, want 200", recNew.Code)
	}
	var body struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(recNew.Body.Bytes(), &body)
	if body.Count != 1 {
		t.Fatalf("tasks count after rotation = %d, want 1", body.Count)
	}
}
