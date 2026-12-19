package api

import (
	"net/http"
)

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	tasks := s.Tasks.All()
	completed := 0
	for _, task := range tasks {
		if task.Status == "done" {
			completed++
		}
	}
	totalNotes := s.Notes.Count()
	writeJSON(w, http.StatusOK, map[string]int{"total_tasks": len(tasks), "completed_tasks": completed, "total_notes": totalNotes})
}
