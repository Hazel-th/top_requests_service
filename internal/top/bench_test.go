package top

import (
	"fmt"
	"testing"
	"time"

	"top_req_service/internal/domain"
)

func BenchmarkWindowStoreAdd(b *testing.B) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		store.Add(domain.SearchEvent{
			EventID:    fmt.Sprintf("evt-%d", i),
			Query:      fmt.Sprintf("query-%d", i%1000),
			OccurredAt: now,
			Actor:      domain.Actor{UserIDHash: fmt.Sprintf("user-%d", i%10000)},
		}, now)
	}
}

func BenchmarkWindowStoreSnapshot(b *testing.B) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)
	for i := 0; i < 10000; i++ {
		store.Add(domain.SearchEvent{
			EventID:    fmt.Sprintf("evt-%d", i),
			Query:      fmt.Sprintf("query-%d", i%1000),
			OccurredAt: now,
			Actor:      domain.Actor{UserIDHash: fmt.Sprintf("user-%d", i)},
		}, now)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = store.Snapshot(now)
	}
}

func BenchmarkRankerTop(b *testing.B) {
	counts := make(map[string]int64, 10000)
	for i := 0; i < 10000; i++ {
		counts[fmt.Sprintf("query-%d", i)] = int64(i % 1000)
	}
	ranker := NewRanker()

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ranker.Top(counts, 1000)
	}
}

func BenchmarkTopCacheGet(b *testing.B) {
	cache := NewTopCache()
	items := make([]domain.TopItem, 1000)
	for i := range items {
		items[i] = domain.TopItem{
			Query: fmt.Sprintf("query-%d", i),
			Count: int64(1000 - i),
		}
	}
	cache.Set(items, time.Now())

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = cache.Get(10)
	}
}

func BenchmarkStopListContainsNormalized(b *testing.B) {
	stopList := NewStopList()
	for i := 0; i < 1000; i++ {
		_, _ = stopList.Add(fmt.Sprintf("query-%d", i))
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = stopList.ContainsNormalized("query-500")
	}
}

func BenchmarkStopListFilterSnapshot(b *testing.B) {
	stopList := NewStopList()
	for i := 0; i < 100; i++ {
		_, _ = stopList.Add(fmt.Sprintf("query-%d", i))
	}

	snapshot := make(map[string]int64, 10000)
	for i := 0; i < 10000; i++ {
		snapshot[fmt.Sprintf("query-%d", i)] = int64(i)
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = stopList.FilterSnapshot(snapshot)
	}
}
