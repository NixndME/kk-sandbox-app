package api

import (
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/notes"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "q query parameter is required")
		return
	}
	if len(q) > 128 {
		q = q[:128]
	}
	tasks := s.Tasks.List(store.TaskFilter{Query: q})
	noteList := s.Notes.List(notes.Filter{Query: q, Limit: 50})
	writeJSON(w, http.StatusOK, map[string]any{
		"query": q,
		"tasks": tasks,
		"notes": noteList,
		"total": len(tasks) + len(noteList),
	})
}
