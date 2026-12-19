package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/notes"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestHandleStats(t *testing.T) {
	srv, h := testServer(t)
	_, _ = srv.Tasks.Create(store.Task{Title: "a", Status: "open"})
	_, _ = srv.Tasks.Create(store.Task{Title: "b", Status: "done"})
	_ = srv.Notes.Create(notes.Note{Title: "n1", Body: "b"})

	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("Expected status code 200, but got %d", rec.Code)
	}

	if rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Errorf("Expected X-Sandbox-Team header to be 'core', but got '%s'", rec.Header().Get("X-Sandbox-Team"))
	}

	var stats map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &stats); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	if stats["total_tasks"] != 2 {
		t.Errorf("Expected total_tasks to be 2, but got %d", stats["total_tasks"])
	}

	if stats["completed_tasks"] != 1 {
		t.Errorf("Expected completed_tasks to be 1, but got %d", stats["completed_tasks"])
	}

	if stats["total_notes"] != 1 {
		t.Errorf("Expected total_notes to be 1, but got %d", stats["total_notes"])
	}
}
