package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func TestExportCSVNeutralizesFormulas(t *testing.T) {
	srv, h := testServer(t)
	_, _ = srv.Tasks.Create(store.Task{Title: "=CMD|calc", Priority: "high"})

	req := httptest.NewRequest(http.MethodGet, "/api/export?format=csv", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("export csv = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "'=CMD|calc") {
		t.Fatalf("CSV formula not escaped: %s", rec.Body.String())
	}
}
