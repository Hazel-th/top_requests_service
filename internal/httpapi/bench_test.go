package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"top_req_service/internal/domain"
	"top_req_service/internal/top"
)

func BenchmarkHTTPTopSearches(b *testing.B) {
	provider := &fakeTopProvider{
		cached: top.CachedTop{
			Items:       []domain.TopItem{{Query: "iphone", Count: 100}},
			GeneratedAt: time.Now(),
		},
	}
	handler := NewHandler(provider, &fakeStopListManager{}, 300, 10, 1000).Routes()
	req := httptest.NewRequest(http.MethodGet, "/v1/top-searches?limit=10", nil)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d", rec.Code)
		}
	}
}
