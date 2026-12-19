package api

import (
	"encoding/json"
	"github.com/NixndME/kk-sandbox-app/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlePriorities(t *testing.T) {
	srv, h := testServer(t)

	// Create tasks with different priorities and an empty string
	task1 := store.Task{Title: "Task1", Priority: "high"}
	task2 := store.Task{Title: "Task2", Priority: "HIGH"}
	task3 := store.Task{Title: "Task3", Priority: "medium"}
	task4 := store.Task{Title: "Task4", Priority: "low"}
	task5 := store.Task{Title: "Task5", Priority: "urgent"}

	_, _ = srv.Tasks.Create(task1)
	_, _ = srv.Tasks.Create(task2)
	_, _ = srv.Tasks.Create(task3)
	_, _ = srv.Tasks.Create(task4)
	_, _ = srv.Tasks.Create(task5)

	// Create a request
	req, err := http.NewRequest("GET", "/api/priorities", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer test-bearer-key")

	// Create a response recorder
	rec := httptest.NewRecorder()

	// Call the handler
	h.ServeHTTP(rec, req)

	// Check the response status code
	if rec.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rec.Code, http.StatusOK)
	}

	// Check the X-Sandbox-Team header
	expectedTeam := "core"
	if rec.Header().Get("X-Sandbox-Team") != expectedTeam {
		t.Errorf("X-Sandbox-Team header wrong: got %v want %v", rec.Header().Get("X-Sandbox-Team"), expectedTeam)
	}

	// Check the response body
	var result map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	expectedPriorities := map[string]int{
		"high":   2,
		"medium": 1,
		"low":    1,
		"unset":  1,
	}

	for priority, count := range expectedPriorities {
		if result[priority] != count {
			t.Errorf("Priority %s count wrong: got %v want %v", priority, result[priority], count)
		}
	}
}
