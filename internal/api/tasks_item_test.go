package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestTaskItemGetUpdateDelete(t *testing.T) {
	srv, h := testServer(t)
	created, _ := srv.Tasks.Create(store.Task{Title: "Resolve merge conflict"})

	req := httptest.NewRequest(http.MethodGet, "/api/tasks/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPut, "/api/tasks/"+created.ID, bytes.NewBufferString(`{"status":"done"}`))
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var updated store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if rec.Code != http.StatusOK || updated.Status != "done" {
		t.Fatalf("PUT status=%d task=%+v", rec.Code, updated)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/tasks/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d", rec.Code)
	}
}
