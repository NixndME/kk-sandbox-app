package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/config"
)

func TestLiveKeyRotationImmediatelyInvalidatesOldKey(t *testing.T) {
	cfg := config.Load()
	cfg.SetAPIKey("key-v1")
	g := NewGuard(cfg)
	h := g.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// v1 succeeds
	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	req.Header.Set("Authorization", "Bearer key-v1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("v1 status = %d, want 200", rec.Code)
	}

	// Rotate live to v2 -> v1 must immediately fail 401 and v2 must pass 200!
	cfg.SetAPIKey("key-v2")
	recOld := httptest.NewRecorder()
	h.ServeHTTP(recOld, req)
	if recOld.Code != http.StatusUnauthorized {
		t.Fatalf("rotated old key status = %d, want 401", recOld.Code)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	req2.Header.Set("Authorization", "Bearer key-v2")
	recNew := httptest.NewRecorder()
	h.ServeHTTP(recNew, req2)
	if recNew.Code != http.StatusOK {
		t.Fatalf("v2 status = %d, want 200", recNew.Code)
	}
	if g.Failures() != 1 {
		t.Fatalf("failures = %d, want 1", g.Failures())
	}
}
