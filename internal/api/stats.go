package api

import (
	"encoding/json"
	"net/http"

	"internal/store"
	"internal/notes"
)

type Server struct {
	Tasks *store.Tasks
	Notes *notes.Notes
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	tasks := s.Tasks.List()
	totalTasks := len(tasks)
	completedTasks := 0

	for _, task := range tasks {
		if task.Done {
			completedTasks++
		}
	}

	totalNotes := len(s.Notes.All())

	stats := struct {
		TotalTasks    int `json:"total_tasks"`
		CompletedTasks int `json:"completed_tasks"`
		TotalNotes    int `json:"total_notes"`
	}{
		TotalTasks:    totalTasks,
		CompletedTasks: completedTasks,
		TotalNotes:    totalNotes,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
