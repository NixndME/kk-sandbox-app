package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	t, err := s.Tasks.Get(r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title    *string `json:"title"`
		Status   *string `json:"status"`
		Priority *string `json:"priority"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	t, err := s.Tasks.Update(r.PathValue("id"), func(tk *store.Task) {
		if in.Title != nil && strings.TrimSpace(*in.Title) != "" {
			tk.Title = strings.TrimSpace(*in.Title)
		}
		if in.Status != nil && *in.Status != "" {
			tk.Status = *in.Status
		}
		if in.Priority != nil && *in.Priority != "" {
			tk.Priority = *in.Priority
		}
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	if err := s.Tasks.Delete(r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	w.Header().Set("X-Sandbox-Team", "core")
	w.WriteHeader(http.StatusNoContent)
}
