package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/notes"
)

func TestBatchTasksAndUpdateNote(t *testing.T) {
	srv, h := testServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks/batch", bytes.NewBufferString(`{"tasks":[{"title":"A","priority":"high"},{"title":"B","priority":"low"}]}`))
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("batch = %d", rec.Code)
	}
	var bres struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &bres)
	if bres.Count != 2 {
		t.Fatalf("batch count = %d, want 2", bres.Count)
	}

	n := srv.Notes.Create(notes.Note{Title: "Draft", Body: "v1"})
	req2 := httptest.NewRequest(http.MethodPut, "/api/notes/"+n.ID, bytes.NewBufferString(`{"title":"Final","body":"v2"}`))
	req2.Header.Set("Authorization", "Bearer test-bearer-key")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("PUT note = %d", rec2.Code)
	}
}
