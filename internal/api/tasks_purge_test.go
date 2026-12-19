package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestHandlePurgeCompletedTasks(t *testing.T) {
	srv, h := testServer(t)
	_, _ = srv.Tasks.Create(store.Task{Title: "keep", Status: "open"})
	_, _ = srv.Tasks.Create(store.Task{Title: "drop", Status: "done"})

	req := httptest.NewRequest(http.MethodDelete, "/api/tasks/completed", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("Expected status code 200, got %d", rec.Code)
	}

	var result map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	if result["deleted"] != 1 {
		t.Errorf("Expected 1 task deleted, got %d", result["deleted"])
	}

	if len(srv.Tasks.All()) != 1 {
		t.Errorf("Expected 1 task remaining, got %d", len(srv.Tasks.All()))
	}
}
