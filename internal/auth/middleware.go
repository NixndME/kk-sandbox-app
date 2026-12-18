package auth

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
)

// KeyProvider returns the currently active API key (may rotate live at runtime).
type KeyProvider interface {
	APIKey() string
}

// Guard enforces Bearer token authentication against a live KeyProvider.
type Guard struct {
	keys     KeyProvider
	failures atomic.Int64
}

func NewGuard(keys KeyProvider) *Guard {
	return &Guard{keys: keys}
}

func (g *Guard) Failures() int64 { return g.failures.Load() }

// Require wraps next so requests must present Authorization: Bearer <current-key> or X-API-Key.
func (g *Guard) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := g.keys.APIKey()
		if expected == "" {
			g.failures.Add(1)
			writeAuthError(w, http.StatusServiceUnavailable, "service API key not configured")
			return
		}
		got := extractToken(r)
		if len(got) == 0 || subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
			g.failures.Add(1)
			w.Header().Set("WWW-Authenticate", "Bearer realm=kk-sandbox-app")
			writeAuthError(w, http.StatusUnauthorized, "invalid or rotated API key")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func extractToken(r *http.Request) string {
	if h := strings.TrimSpace(r.Header.Get("Authorization")); h != "" {
		if strings.HasPrefix(strings.ToLower(h), "bearer ") {
			return strings.TrimSpace(h[7:])
		}
	}
	return strings.TrimSpace(r.Header.Get("X-API-Key"))
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Sandbox-Team", "core")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
