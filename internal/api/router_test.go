package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/config"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestRouterSetsTeamHeaderAndCountsRequests(t *testing.T) {
	cfg := config.Load()
	tasks, _ := store.NewTaskStore("")
	srv := NewServer(cfg, tasks)
	h := srv.Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Fatalf("unexpected response: %d", rec.Code)
	}
	if srv.Requests.Load() != 1 {
		t.Fatalf("requests = %d, want 1", srv.Requests.Load())
	}
}
