package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleInfo(t *testing.T) {
	_, h := testServer(t)
	req, err := http.NewRequest("GET", "/api/info", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if rec.Header().Get("X-Sandbox-Team") != "core" {
		t.Errorf("Expected X-Sandbox-Team: core, got %s", rec.Header().Get("X-Sandbox-Team"))
	}
	resp := make(map[string]interface{})
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["service"] != "kk-sandbox-app" {
		t.Errorf("Expected service: kk-sandbox-app, got %v", resp["service"])
	}
}
