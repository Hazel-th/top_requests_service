package top

import (
	"sync"
	"time"
)

type EventDeduplicator struct {
	shards []eventShard
}

type eventShard struct {
	mu      sync.Mutex
	buckets map[int64][]string
	seen    map[string]int64
}

func NewEventDeduplicator(shardCount int) *EventDeduplicator {
	if shardCount < 1 {
		shardCount = 1
	}

	shards := make([]eventShard, shardCount)
	for i := range shards {
		shards[i] = eventShard{
			buckets: make(map[int64][]string),
			seen:    make(map[string]int64),
		}
	}

	return &EventDeduplicator{shards: shards}
}

func (d *EventDeduplicator) Remember(eventID string, bucketSecond int64, now time.Time, windowSize time.Duration) bool {
	if eventID == "" {
		return true
	}

	shard := d.shardFor(eventID)
	shard.mu.Lock()
	defer shard.mu.Unlock()

	shard.pruneLocked(now, windowSize)
	if _, exists := shard.seen[eventID]; exists {
		return false
	}

	shard.seen[eventID] = bucketSecond
	shard.buckets[bucketSecond] = append(shard.buckets[bucketSecond], eventID)
	return true
}

func (d *EventDeduplicator) Prune(now time.Time, windowSize time.Duration) {
	var wg sync.WaitGroup
	wg.Add(len(d.shards))
	for i := range d.shards {
		go func(shardIndex int) {
			defer wg.Done()

			shard := &d.shards[shardIndex]
			shard.mu.Lock()
			defer shard.mu.Unlock()

			shard.pruneLocked(now, windowSize)
		}(i)
	}
	wg.Wait()
}

func (d *EventDeduplicator) shardFor(eventID string) *eventShard {
	return &d.shards[stringHash(eventID)%uint64(len(d.shards))]
}

func (s *eventShard) pruneLocked(now time.Time, windowSize time.Duration) {
	cutoffSecond := now.Add(-windowSize).Unix()
	for bucketSecond, eventIDs := range s.buckets {
		if bucketSecond >= cutoffSecond {
			continue
		}

		for _, eventID := range eventIDs {
			if s.seen[eventID] == bucketSecond {
				delete(s.seen, eventID)
			}
		}
		delete(s.buckets, bucketSecond)
	}
}
