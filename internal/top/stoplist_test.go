package top

import (
	"reflect"
	"strings"
	"testing"
)

func TestStopListAddsNormalizesAndListsQueries(t *testing.T) {
	stopList := NewStopList()

	query, err := stopList.Add("  CaSiNo   Online ")
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if query != "casino online" {
		t.Fatalf("normalized query = %q, want %q", query, "casino online")
	}

	got := stopList.Snapshot()
	want := []string{"casino online"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
}

func TestStopListRemoveIsIdempotent(t *testing.T) {
	stopList := NewStopList()
	_, _ = stopList.Add("spam")

	removed, err := stopList.Remove("  SPAM ")
	if err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if removed != "spam" {
		t.Fatalf("removed query = %q, want %q", removed, "spam")
	}

	removed, err = stopList.Remove("spam")
	if err != nil {
		t.Fatalf("second Remove() error = %v", err)
	}
	if removed != "spam" {
		t.Fatalf("second removed query = %q, want %q", removed, "spam")
	}

	if got := stopList.Snapshot(); len(got) != 0 {
		t.Fatalf("Snapshot() = %#v, want empty list", got)
	}
}

func TestStopListRejectsInvalidQuery(t *testing.T) {
	stopList := NewStopList()

	tests := []string{
		"",
		"  \t\n  ",
		strings.Repeat("a", maxStopListQueryLength+1),
	}

	for _, query := range tests {
		t.Run(query, func(t *testing.T) {
			if _, err := stopList.Add(query); err == nil {
				t.Fatal("Add() error = nil, want error")
			}
			if _, err := stopList.Remove(query); err == nil {
				t.Fatal("Remove() error = nil, want error")
			}
		})
	}
}

func TestStopListSnapshotIsSortedAndCopied(t *testing.T) {
	stopList := NewStopList()
	_, _ = stopList.Add("zebra")
	_, _ = stopList.Add("apple")

	got := stopList.Snapshot()
	want := []string{"apple", "zebra"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}

	got[0] = "mutated"
	got = stopList.Snapshot()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() after mutation = %#v, want %#v", got, want)
	}
}

func TestStopListFilterSnapshot(t *testing.T) {
	stopList := NewStopList()
	_, _ = stopList.Add("casino")

	source := map[string]int64{
		"book":   3,
		"casino": 9,
	}

	got := stopList.FilterSnapshot(source)
	want := map[string]int64{"book": 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterSnapshot() = %#v, want %#v", got, want)
	}
	if source["casino"] != 9 {
		t.Fatalf("source snapshot was mutated: %#v", source)
	}
}
