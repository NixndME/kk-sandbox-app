package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/notes"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestSearchAcrossTasksAndNotes(t *testing.T) {
	srv, h := testServer(t)
	_, _ = srv.Tasks.Create(store.Task{Title: "Rotate Postmark key"})
	srv.Notes.Create(notes.Note{Title: "Postmark incident", Body: "Blast radius verified", Tags: []string{"sec"}})

	req := httptest.NewRequest(http.MethodGet, "/api/search?q=postmark", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("search = %d", rec.Code)
	}
	var res struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Total != 2 {
		t.Fatalf("total = %d, want 2", res.Total)
	}
}
