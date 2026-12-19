package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleNotesSummary(t *testing.T) {
	_, h := testServer(t)

	// Create 2 notes with different body lengths
	createNote := func(title, body string) {
		payload := map[string]string{
			"title": title,
			"body":  body,
		}
		data, _ := json.Marshal(payload)
		req := httptest.NewRequest("POST", "/api/notes", bytes.NewReader(data))
		req.Header.Set("Authorization", "Bearer test-bearer-key")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("Failed to create note %s: status %d", title, rec.Code)
		}
	}
	createNote("note1", "hello")
	createNote("note2", "world123")

	// Call GET /api/notes/summary with Bearer test-bearer-key
	req := httptest.NewRequest("GET", "/api/notes/summary", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	// Assert status 200, X-Sandbox-Team == core, and counts
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Errorf("Expected X-Sandbox-Team: core, got %s", rec.Header().Get("X-Sandbox-Team"))
	}
	var result map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to unmarshal response body: %v", err)
	}
	if result["total_notes"] != 2 {
		t.Errorf("Expected total_notes: 2, got %d", result["total_notes"])
	}
	expectedChars := len("hello") + len("world123")
	if result["total_chars"] != expectedChars {
		t.Errorf("Expected total_chars: %d, got %d", expectedChars, result["total_chars"])
	}
}
