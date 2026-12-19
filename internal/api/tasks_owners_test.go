package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleTaskOwners(t *testing.T) {
	_, h := testServer(t)

	// Create 3 tasks with owners alice, bob, and empty
	createTaskWithOwner := func(title, owner string) {
		body := `{"title":"` + title + `"`
		if owner != "" {
			body += `,"owner":"` + owner + `"`
		}
		body += `}`
		req := httptest.NewRequest("POST", "/api/tasks", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer test-bearer-key")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("Failed to create task %s: status %d", title, rec.Code)
		}
	}
	createTaskWithOwner("task1", "alice")
	createTaskWithOwner("task2", "bob")
	createTaskWithOwner("task3", "")

	// Call GET /api/tasks/owners with Bearer test-bearer-key
	req := httptest.NewRequest("GET", "/api/tasks/owners", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	// Assert status 200, X-Sandbox-Team == core, and map[string]int counts alice=1, bob=1, unassigned=1
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Errorf("Expected X-Sandbox-Team: core, got %s", rec.Header().Get("X-Sandbox-Team"))
	}
	var counts map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &counts); err != nil {
		t.Fatalf("Failed to unmarshal response body: %v", err)
	}
	if counts["alice"] != 1 {
		t.Errorf("Expected alice count: 1, got %d", counts["alice"])
	}
	if counts["bob"] != 1 {
		t.Errorf("Expected bob count: 1, got %d", counts["bob"])
	}
	if counts["unassigned"] != 1 {
		t.Errorf("Expected unassigned count: 1, got %d", counts["unassigned"])
	}
}
