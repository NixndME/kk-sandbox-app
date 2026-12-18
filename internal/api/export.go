package api

import (
	"encoding/csv"
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/notes"
	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func safeCSVCell(s string) string {
	if s == "" {
		return ""
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	tasks := s.Tasks.List(store.TaskFilter{})
	noteList := s.Notes.List(notes.Filter{})
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=kk-sandbox-export.csv")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Sandbox-Team", "core")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"kind", "id", "title", "status", "priority"})
		for _, t := range tasks {
			_ = cw.Write([]string{"task", t.ID, safeCSVCell(t.Title), safeCSVCell(t.Status), safeCSVCell(t.Priority)})
		}
		for _, n := range noteList {
			_ = cw.Write([]string{"note", n.ID, safeCSVCell(n.Title), "note", ""})
		}
		cw.Flush()
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tasks": tasks,
		"notes": noteList,
	})
}
