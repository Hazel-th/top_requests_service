package checker

import (
	"testing"
)

func TestLoadEventForIndexVariesQueryActorAndEventID(t *testing.T) {
	event := LoadEventForIndex(42, "load-query", 10)

	if event.EventID != "load-42" {
		t.Fatalf("event_id = %q, want %q", event.EventID, "load-42")
	}
	if event.Query != "load-query-2" {
		t.Fatalf("query = %q, want %q", event.Query, "load-query-2")
	}
	if event.UserIDHash != "load-user-42" {
		t.Fatalf("user_id_hash = %q, want %q", event.UserIDHash, "load-user-42")
	}
}

func TestLoadEventForIndexUsesSafeDefaults(t *testing.T) {
	event := LoadEventForIndex(0, "", 0)

	if event.EventID == "" {
		t.Fatal("event_id is empty")
	}
	if event.Query != "load-query-0" {
		t.Fatalf("query = %q, want %q", event.Query, "load-query-0")
	}
	if event.UserIDHash == "" {
		t.Fatal("user_id_hash is empty")
	}
}
