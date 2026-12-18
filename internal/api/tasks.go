package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	due := strings.TrimSpace(q.Get("due_before"))
	if !validDueDate(due) {
		writeError(w, http.StatusBadRequest, "due_before must be YYYY-MM-DD")
		return
	}
	prio := strings.TrimSpace(q.Get("priority"))
	if !validPriority(prio) {
		writeError(w, http.StatusBadRequest, "priority must be low, medium, or high")
		return
	}
	st := strings.TrimSpace(q.Get("status"))
	if !validStatus(st) {
		writeError(w, http.StatusBadRequest, "status must be open, in_progress, or done")
		return
	}
	list := s.Tasks.List(store.TaskFilter{
		Status:    st,
		Priority:  prio,
		DueBefore: due,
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
	if !validPriority(in.Priority) {
		writeError(w, http.StatusBadRequest, "priority must be low, medium, or high")
		return
	}
	if !validDueDate(strings.TrimSpace(in.DueDate)) {
		writeError(w, http.StatusBadRequest, "due_date must be YYYY-MM-DD")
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
