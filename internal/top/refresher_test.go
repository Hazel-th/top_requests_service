package top

import (
	"reflect"
	"testing"
	"time"

	"top_req_service/internal/domain"
)

func TestSnapshotRefresherFiltersStopListBeforeRanking(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	window := NewWindowStore(5*time.Minute, 10*time.Second)
	ranker := NewRanker()
	cache := NewTopCache()
	stopList := NewStopList()

	window.Add(domain.SearchEvent{
		EventID:    "evt-1",
		Query:      "casino",
		OccurredAt: now,
		Actor:      domain.Actor{UserIDHash: "user-1"},
	}, now)
	window.Add(domain.SearchEvent{
		EventID:    "evt-2",
		Query:      "book",
		OccurredAt: now,
		Actor:      domain.Actor{UserIDHash: "user-2"},
	}, now)
	_, _ = stopList.Add("casino")

	refresher := NewSnapshotRefresher(window, ranker, cache, stopList, 1000, func() time.Time {
		return now
	})
	refresher.RefreshOnce()

	got := cache.Get(10).Items
	want := []domain.TopItem{{Query: "book", Count: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cached items = %#v, want %#v", got, want)
	}
}
