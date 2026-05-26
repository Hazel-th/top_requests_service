package top

import (
	"reflect"
	"testing"

	"top_req_service/internal/domain"
)

func TestRankerTopSortsByCountThenQuery(t *testing.T) {
	ranker := NewRanker()
	counts := map[string]int64{
		"zebra":  5,
		"apple":  5,
		"camera": 9,
		"book":   1,
	}

	got := ranker.Top(counts, 3)
	want := []domain.TopItem{
		{Query: "camera", Count: 9},
		{Query: "apple", Count: 5},
		{Query: "zebra", Count: 5},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Top() = %#v, want %#v", got, want)
	}
}

func TestRankerTopParallelPathKeepsDeterministicOrder(t *testing.T) {
	ranker := newRanker(2, 1)
	counts := map[string]int64{
		"zebra":  5,
		"apple":  5,
		"camera": 9,
		"book":   1,
		"phone":  8,
		"watch":  8,
	}

	got := ranker.Top(counts, 4)
	want := []domain.TopItem{
		{Query: "camera", Count: 9},
		{Query: "phone", Count: 8},
		{Query: "watch", Count: 8},
		{Query: "apple", Count: 5},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Top() = %#v, want %#v", got, want)
	}
}
