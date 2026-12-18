package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/config"
)

func TestHealthzAndVersion(t *testing.T) {
	h := NewMux()
	for _, path := range []string{"/healthz", "/version", "/greet?name=Keykaav"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
		if rec.Header().Get("X-Sandbox-Team") != "core" {
			t.Fatalf("%s missing X-Sandbox-Team", path)
		}
	}
}

func TestStatusDoesNotLeakRawSecret(t *testing.T) {
	cfg := config.Load()
	cfg.SetAPIKey("super-secret-value-never-leak")
	rec := httptest.NewRecorder()
	NewMuxWithConfig(cfg).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "super-secret-value-never-leak") {
		t.Fatalf("unexpected /status: %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ready"] != true {
		t.Fatalf("ready=%v", body["ready"])
	}
}
