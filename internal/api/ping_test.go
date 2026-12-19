package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlePing(t *testing.T) {
	_, h := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Errorf("Expected status code 200, got %d", rec.Code)
	}

	if rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Errorf("Expected X-Sandbox-Team header to be 'core', got %s", rec.Header().Get("X-Sandbox-Team"))
	}

	var m map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&m); err != nil {
		t.Errorf("Failed to decode response body: %v", err)
	}

	if m["pong"] != true {
		t.Errorf("Expected 'pong': true, got %v", m["pong"])
	}
}
