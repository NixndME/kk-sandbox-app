package api

import "encoding/json"	"github.com/NixndME/kk-sandbox-app/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleTasksOwners(t *testing.T) {
	srv, h := testServer(t)
	srv.Tasks.Create(store.Task{Title: "t1", Owner: "alice"})
	srv.Tasks.Create(store.Task{Title: "t2", Owner: "bob"})
	srv.Tasks.Create(store.Task{Title: "t3"})

	req := httptest.NewRequest(http.MethodGet, "/api/tasks/owners", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("Expected status code 200, but got %d", rec.Code)
	}

	if rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Errorf("Expected X-Sandbox-Team header to be 'core', but got '%s'", rec.Header().Get("X-Sandbox-Team"))
	}

	var counts map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	alice, ok := data["alice"]
	if !ok || alice != 1 {
		t.Errorf("Expected alice to be 1, but got %v", alice)
	}

	bob, ok := data["bob"]
	if !ok || bob != 1 {
		t.Errorf("Expected bob to be 1, but got %v", bob)
	}

	unassigned, ok := data["unassigned"]
	if !ok || unassigned != 1 {
		t.Errorf("Expected unassigned to be 1, but got %v", unassigned)
	}

}
