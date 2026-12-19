package api

import (
	"net/http"
	"strings"
)

func (s *Server) handleTaskOwners(w http.ResponseWriter, r *http.Request) {
	counts := make(map[string]int)
	for _, t := range s.Tasks.All() {
		owner := strings.TrimSpace(t.Owner)
		if owner == "" {
			owner = "unassigned"
		}
		counts[owner]++
	}
	writeJSON(w, http.StatusOK, counts)
}
