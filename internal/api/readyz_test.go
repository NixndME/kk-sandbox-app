package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadyzReturns503WhileDraining(t *testing.T) {
	srv, h := testServer(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("readyz = %d, want 200", rec.Code)
	}
	srv.Draining.Store(true)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("draining readyz = %d, want 503", rec2.Code)
	}
}
