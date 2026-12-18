package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestTasksQueryValidationAndFiltering(t *testing.T) {
	srv, h := testServer(t)
	_, _ = srv.Tasks.Create(store.Task{Title: "Patch TLS", Priority: "high", DueDate: "2026-12-20"})
	_, _ = srv.Tasks.Create(store.Task{Title: "Cleanup docs", Priority: "low", DueDate: "2027-03-01"})

	// Invalid date -> 400
	req := httptest.NewRequest(http.MethodGet, "/api/tasks?due_before=not-a-date", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad due_before = %d, want 400", rec.Code)
	}

	// Valid filter -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/tasks?status=open&priority=high&due_before=2026-12-31", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid filter = %d, want 200", rec.Code)
	}
}
