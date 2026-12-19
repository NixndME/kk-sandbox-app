package api

import (
	"net/http"
	"strings"
)

func (s *Server) handlePriorities(w http.ResponseWriter, r *http.Request) {
	counts := map[string]int{"high": 0, "medium": 0, "low": 0, "unset": 0}

	for _, task := range s.Tasks.All() {
		switch strings.ToLower(strings.TrimSpace(task.Priority)) {
		case "high":
			counts["high"]++
		case "medium":
			counts["medium"]++
		case "low":
			counts["low"]++
		default:
			counts["unset"]++
		}
	}

	writeJSON(w, http.StatusOK, counts)
}
