package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NixndME/kk-sandbox-app/internal/store"
)

func BenchmarkSearch(b *testing.B) {
	srv, h := testServer(&testing.T{})
	for i := 0; i < 50; i++ {
		_, _ = srv.Tasks.Create(store.Task{Title: "Benchmark task item"})
	}
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=benchmark", nil)
	req.Header.Set("Authorization", "Bearer test-bearer-key")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
}
