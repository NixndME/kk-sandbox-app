package api

import (
	"net/http"
)

func (s *Server) handleNotesSummary(w http.ResponseWriter, r *http.Request) {
	all := s.Notes.All()
	totalChars := 0
	for _, n := range all {
		totalChars += len(n.Body)
	}
	writeJSON(w, http.StatusOK, map[string]int{"total_notes": len(all), "total_chars": totalChars})
}
