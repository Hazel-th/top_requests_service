package top

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"top_req_service/internal/domain"
)

func TestWindowStoreAddsEventsAndReturnsSnapshot(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	store.Add(searchEvent("evt-1", "iphone", "user-1", now.Add(-2*time.Second)), now)
	store.Add(searchEvent("evt-2", "iphone", "user-1", now.Add(-1*time.Second)), now)
	store.Add(searchEvent("evt-3", "book", "user-2", now), now)

	got := store.Snapshot(now)
	want := map[string]int64{"iphone": 2, "book": 1}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
}

func TestWindowStoreExpiresOldBuckets(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	store.Add(searchEvent("evt-old", "old", "user-1", now.Add(-6*time.Minute)), now)
	store.Add(searchEvent("evt-fresh", "fresh", "user-1", now.Add(-30*time.Second)), now)

	got := store.Snapshot(now)
	want := map[string]int64{"fresh": 1}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
}

func TestWindowStoreRejectsFarFutureEvents(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	accepted := store.Add(searchEvent("evt-future", "future", "user-1", now.Add(11*time.Second)), now)
	if accepted {
		t.Fatal("Add() accepted a far future event")
	}

	got := store.Snapshot(now)
	if len(got) != 0 {
		t.Fatalf("Snapshot() length = %d, want 0", len(got))
	}
}

func TestWindowStoreSnapshotIsACopy(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)
	store.Add(searchEvent("evt-1", "iphone", "user-1", now), now)

	snapshot := store.Snapshot(now)
	snapshot["iphone"] = 100

	got := store.Snapshot(now)["iphone"]
	if got != 1 {
		t.Fatalf("stored count = %d, want 1", got)
	}
}

func TestWindowStoreCapsSingleActorContribution(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	for i := 0; i < 5; i++ {
		store.Add(searchEvent(fmt.Sprintf("evt-%d", i), "iphone", "same-user", now), now)
	}

	got := store.Snapshot(now)
	want := map[string]int64{"iphone": 3}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
}

func TestWindowStoreCapMovesWithSlidingWindow(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 10, 0, time.UTC)
	store := NewWindowStore(5*time.Second, 10*time.Second)

	store.Add(searchEvent("evt-1", "iphone", "same-user", now.Add(-4*time.Second)), now)
	store.Add(searchEvent("evt-2", "iphone", "same-user", now.Add(-3*time.Second)), now)
	store.Add(searchEvent("evt-3", "iphone", "same-user", now.Add(-2*time.Second)), now)
	store.Add(searchEvent("evt-4", "iphone", "same-user", now.Add(-1*time.Second)), now)

	got := store.Snapshot(now.Add(2 * time.Second))
	want := map[string]int64{"iphone": 3}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
}

func TestWindowStoreDeduplicatesEventID(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	store.Add(searchEvent("evt-1", "iphone", "user-1", now), now)
	store.Add(searchEvent("evt-1", "iphone", "user-1", now), now)

	got := store.Snapshot(now)
	want := map[string]int64{"iphone": 1}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
}

func TestWindowStoreIgnoresBotEvents(t *testing.T) {
	now := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	store := NewWindowStore(5*time.Minute, 10*time.Second)

	event := searchEvent("evt-1", "iphone", "user-1", now)
	event.IsBot = true

	accepted := store.Add(event, now)
	if accepted {
		t.Fatal("Add() accepted a bot event")
	}

	got := store.Snapshot(now)
	if len(got) != 0 {
		t.Fatalf("Snapshot() length = %d, want 0", len(got))
	}
}

func searchEvent(eventID, query, userIDHash string, occurredAt time.Time) domain.SearchEvent {
	return domain.SearchEvent{
		EventID:    eventID,
		Query:      query,
		OccurredAt: occurredAt,
		Actor: domain.Actor{
			UserIDHash: userIDHash,
		},
	}
}
