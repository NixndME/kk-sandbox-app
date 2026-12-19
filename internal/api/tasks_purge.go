package api

import (
	"net/http"
)

func (s *Server) handlePurgeCompletedTasks(w http.ResponseWriter, r *http.Request) {
	var deleted int
	for _, task := range s.Tasks.All() {
		if task.Status == "done" {
			if err := s.Tasks.Delete(task.ID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			deleted++
		}
	}
	writeJSON(w, http.StatusOK, map[string]int{"deleted": deleted})
}
