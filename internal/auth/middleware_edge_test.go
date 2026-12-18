package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/config"
)

func TestMissingAndUnconfiguredKeyErrors(t *testing.T) {
	cfg := config.Load()
	cfg.SetAPIKey("")
	g := NewGuard(cfg)
	h := g.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tasks", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured key status = %d, want 503", rec.Code)
	}

	cfg.SetAPIKey("valid-key")
	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	req.Header.Set("X-API-Key", "valid-key")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusOK {
		t.Fatalf("X-API-Key header status = %d, want 200", rec2.Code)
	}
}
