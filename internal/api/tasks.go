package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list := s.Tasks.List(store.TaskFilter{
		Status:    q.Get("status"),
		Priority:  q.Get("priority"),
		DueBefore: q.Get("due_before"),
		Query:     q.Get("q"),
	})
	writeJSON(w, http.StatusOK, map[string]any{"tasks": list, "count": len(list)})
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title    string `json:"title"`
		Priority string `json:"priority"`
		DueDate  string `json:"due_date"`
		Owner    string `json:"owner"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if strings.TrimSpace(in.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if in.Priority != "" && in.Priority != "low" && in.Priority != "medium" && in.Priority != "high" {
		writeError(w, http.StatusBadRequest, "priority must be low, medium, or high")
		return
	}
	t, err := s.Tasks.Create(store.Task{
		Title:    strings.TrimSpace(in.Title),
		Priority: in.Priority,
		DueDate:  strings.TrimSpace(in.DueDate),
		Owner:    strings.TrimSpace(in.Owner),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save task")
		return
	}
	writeJSON(w, http.StatusCreated, t)
}
