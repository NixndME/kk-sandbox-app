package api

import (
	"net/http"
)

func (s *Server) handlePriorities(w http.ResponseWriter, r *http.Request) {
	counts := map[string]int{"high": 0, "medium": 0, "low": 0, "unset": 0}

	for _, task := range s.Tasks.All() {
		priority := "unset"
		if task.Priority == "high" {
			priority = "high"
		} else if task.Priority == "medium" {
			priority = "medium"
		} else if task.Priority == "low" {
			priority = "low"
		}
		counts[priority]++
	}

	writeJSON(w, http.StatusOK, counts)
}
