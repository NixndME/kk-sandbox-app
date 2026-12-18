package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func (s *Server) handleBatchCreateTasks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tasks []struct {
			Title    string `json:"title"`
			Priority string `json:"priority"`
		} `json:"tasks"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if len(in.Tasks) == 0 || len(in.Tasks) > 50 {
		writeError(w, http.StatusBadRequest, "tasks batch must contain 1 to 50 items")
		return
	}
	created := make([]store.Task, 0, len(in.Tasks))
	for _, item := range in.Tasks {
		if strings.TrimSpace(item.Title) == "" || !validPriority(item.Priority) {
			writeError(w, http.StatusBadRequest, "each task requires a title and valid priority")
			return
		}
		t, err := s.Tasks.Create(store.Task{Title: strings.TrimSpace(item.Title), Priority: item.Priority})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create batch task")
			return
		}
		created = append(created, t)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"created": created, "count": len(created)})
}
