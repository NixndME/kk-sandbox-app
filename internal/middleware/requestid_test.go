package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestID(t *testing.T) {
	// Create a test handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Test case 1: No X-Request-ID header
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	w1 := httptest.NewRecorder()
	RequestID(testHandler).ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w1.Code)
	}
	requestID1 := w1.Result().Header.Get("X-Request-ID")
	if requestID1 == "" {
		t.Errorf("Expected non-empty X-Request-ID header, got empty")
	}
	if len(requestID1) != 16 {
		t.Errorf("Expected 16-char hex X-Request-ID, got %s", requestID1)
	}

	// Test case 2: X-Request-ID header present
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("X-Request-ID", "req-abc-123")
	w2 := httptest.NewRecorder()
	RequestID(testHandler).ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w2.Code)
	}
	requestID2 := w2.Result().Header.Get("X-Request-ID")
	if requestID2 != "req-abc-123" {
		t.Errorf("Expected X-Request-ID to be unchanged, got %s", requestID2)
	}
}
