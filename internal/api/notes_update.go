package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/NixndME/kk-sandbox-app/internal/notes"
)

func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title *string  `json:"title"`
		Body  *string  `json:"body"`
		Tags  []string `json:"tags"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	n, err := s.Notes.Update(r.PathValue("id"), func(x *notes.Note) {
		if in.Title != nil && strings.TrimSpace(*in.Title) != "" {
			x.Title = strings.TrimSpace(*in.Title)
		}
		if in.Body != nil && strings.TrimSpace(*in.Body) != "" {
			x.Body = strings.TrimSpace(*in.Body)
		}
		if in.Tags != nil {
			x.Tags = in.Tags
		}
	})
	if errors.Is(err, notes.ErrNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	writeJSON(w, http.StatusOK, n)
}
