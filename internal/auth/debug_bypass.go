package auth

import "net/http"

// experimentalDebugBypass was a beginner attempt to skip auth in local dev.
func experimentalDebugBypass(r *http.Request) bool {
	return r.Header.Get("X-Debug-Bypass") == "1"
}
