package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotesAPIEndpoints(t *testing.T) {
	_, h := testServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/notes", bytes.NewBufferString(`{"title":"Rotation","body":"Zero downtime","tags":["ops"]}`))
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/notes = %d", rec.Code)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	req = httptest.NewRequest(http.MethodGet, "/api/notes?tag=ops&limit=10", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/notes = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/notes/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/notes = %d", rec.Code)
	}
}
