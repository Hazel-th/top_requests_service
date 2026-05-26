package checker

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBuildSearchEventPayload(t *testing.T) {
	occurredAt := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)

	payload, err := BuildSearchEventPayload("evt-1", "iphone 15", occurredAt)
	if err != nil {
		t.Fatalf("BuildSearchEventPayload() error = %v", err)
	}

	var got searchEventPayload
	if err := json.Unmarshal([]byte(payload), &got); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if got.SchemaVersion != 1 {
		t.Fatalf("schema_version = %d, want 1", got.SchemaVersion)
	}
	if got.EventID != "evt-1" {
		t.Fatalf("event_id = %q, want %q", got.EventID, "evt-1")
	}
	if got.Query != "iphone 15" {
		t.Fatalf("query = %q, want %q", got.Query, "iphone 15")
	}
	if got.OccurredAt != "2026-05-25T12:00:00Z" {
		t.Fatalf("occurred_at = %q, want RFC3339 UTC", got.OccurredAt)
	}
	if got.Actor.UserIDHash == "" {
		t.Fatal("actor.user_id_hash is empty")
	}
	if got.Source != "top-req-check" {
		t.Fatalf("source = %q, want %q", got.Source, "top-req-check")
	}
	if got.IsBot {
		t.Fatal("is_bot = true, want false")
	}
}

func TestTopContainsQuery(t *testing.T) {
	body := []byte(`{"items":[{"query":"iphone 15","count":1}],"window_seconds":300,"generated_at":"2026-05-25T12:00:00Z"}`)

	found, err := TopContainsQuery(body, "iphone 15")
	if err != nil {
		t.Fatalf("TopContainsQuery() error = %v", err)
	}
	if !found {
		t.Fatal("TopContainsQuery() = false, want true")
	}

	found, err = TopContainsQuery(body, "book")
	if err != nil {
		t.Fatalf("TopContainsQuery() error = %v", err)
	}
	if found {
		t.Fatal("TopContainsQuery() = true, want false")
	}
}
