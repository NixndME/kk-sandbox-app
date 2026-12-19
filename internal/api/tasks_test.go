package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/config"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func testServer(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	cfg := config.Load()
	cfg.SetAPIKey("test-bearer-key")
	tasks, err := store.NewTaskStore("")
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(cfg, tasks)
	return srv, srv.Handler()
}

func TestTasksListAndCreateAuthAndValidation(t *testing.T) {
	_, h := testServer(t)

	// Missing auth -> 401
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tasks", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d, want 401", rec.Code)
	}

	// Empty title -> 400
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":""}`))
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty title status = %d, want 400", rec.Code)
	}

	// Invalid priority -> 400
	req = httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"Fix CI","priority":"extreme"}`))
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad priority status = %d, want 400", rec.Code)
	}

	// Valid create -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"Wire key rotation","priority":"high"}`))
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", rec.Code)
	}

	// List returns 1 task
	req = httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Count != 1 {
		t.Fatalf("count = %d, want 1", out.Count)
	}
}
