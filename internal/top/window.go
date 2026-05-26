package top

import (
	"strings"
	"sync"
	"time"

	"top_req_service/internal/domain"
)

const (
	defaultWindowShardCount         = 32
	defaultPerActorQueryLimit       = 3
	defaultAnonymousActorQueryLimit = 1
	anonymousActorKey               = "unknown"
)

type WindowStore struct {
	windowSize               time.Duration
	futureTolerance          time.Duration
	perActorQueryLimit       int64
	anonymousActorQueryLimit int64
	deduplicator             *EventDeduplicator
	shards                   []windowShard
}

type windowShard struct {
	mu          sync.Mutex
	buckets     map[int64]*windowBucket
	actorTotals map[actorQueryKey]int64
}

type windowBucket struct {
	actorCounts map[actorQueryKey]int64
}

type actorQueryKey struct {
	query string
	actor string
}

func NewWindowStore(windowSize, futureTolerance time.Duration) *WindowStore {
	return newWindowStore(windowSize, futureTolerance, defaultWindowShardCount)
}

func NewWindowStoreWithLimits(windowSize, futureTolerance time.Duration, perActorQueryLimit, anonymousActorQueryLimit int64) *WindowStore {
	return newWindowStoreWithLimits(
		windowSize,
		futureTolerance,
		defaultWindowShardCount,
		perActorQueryLimit,
		anonymousActorQueryLimit,
	)
}

func newWindowStore(windowSize, futureTolerance time.Duration, shardCount int) *WindowStore {
	return newWindowStoreWithLimits(
		windowSize,
		futureTolerance,
		shardCount,
		defaultPerActorQueryLimit,
		defaultAnonymousActorQueryLimit,
	)
}

func newWindowStoreWithLimits(
	windowSize time.Duration,
	futureTolerance time.Duration,
	shardCount int,
	perActorQueryLimit int64,
	anonymousActorQueryLimit int64,
) *WindowStore {
	if shardCount < 1 {
		shardCount = 1
	}
	if perActorQueryLimit < 1 {
		perActorQueryLimit = defaultPerActorQueryLimit
	}
	if anonymousActorQueryLimit < 1 {
		anonymousActorQueryLimit = defaultAnonymousActorQueryLimit
	}

	shards := make([]windowShard, shardCount)
	for i := range shards {
		shards[i] = windowShard{
			buckets:     make(map[int64]*windowBucket),
			actorTotals: make(map[actorQueryKey]int64),
		}
	}

	return &WindowStore{
		windowSize:               windowSize,
		futureTolerance:          futureTolerance,
		perActorQueryLimit:       perActorQueryLimit,
		anonymousActorQueryLimit: anonymousActorQueryLimit,
		deduplicator:             NewEventDeduplicator(shardCount),
		shards:                   shards,
	}
}

func (s *WindowStore) Add(event domain.SearchEvent, now time.Time) bool {
	if event.Query == "" {
		return false
	}
	if event.IsBot {
		return false
	}
	if event.OccurredAt.Before(now.Add(-s.windowSize)) {
		return false
	}
	if event.OccurredAt.After(now.Add(s.futureTolerance)) {
		return false
	}

	eventID := strings.TrimSpace(event.EventID)
	bucketSecond := event.OccurredAt.Truncate(time.Second).Unix()
	if !s.deduplicator.Remember(eventID, bucketSecond, now, s.windowSize) {
		return false
	}

	shard := s.shardFor(event.Query)
	shard.mu.Lock()
	defer shard.mu.Unlock()

	shard.pruneLocked(now, s.windowSize)

	bucket := shard.buckets[bucketSecond]
	if bucket == nil {
		bucket = &windowBucket{
			actorCounts: make(map[actorQueryKey]int64),
		}
		shard.buckets[bucketSecond] = bucket
	}

	actorKey := event.Actor.Key()
	queryActor := actorQueryKey{
		query: event.Query,
		actor: actorKey,
	}

	actorCount := shard.actorTotals[queryActor]
	bucket.actorCounts[queryActor]++
	shard.actorTotals[queryActor]++

	return actorCount < s.actorLimit(actorKey)
}

func (s *WindowStore) Snapshot(now time.Time) map[string]int64 {
	shardSnapshots := make([]map[string]int64, len(s.shards))

	var wg sync.WaitGroup
	wg.Add(len(s.shards))
	for i := range s.shards {
		go func(shardIndex int) {
			defer wg.Done()
			shardSnapshots[shardIndex] = s.shards[shardIndex].snapshot(
				now,
				s.windowSize,
				s.perActorQueryLimit,
				s.anonymousActorQueryLimit,
			)
		}(i)
	}
	wg.Wait()

	snapshot := make(map[string]int64)
	for _, shardSnapshot := range shardSnapshots {
		for query, count := range shardSnapshot {
			snapshot[query] += count
		}
	}
	s.deduplicator.Prune(now, s.windowSize)
	return snapshot
}

func (s *WindowStore) shardFor(query string) *windowShard {
	return &s.shards[stringHash(query)%uint64(len(s.shards))]
}

func (s *WindowStore) actorLimit(actorKey string) int64 {
	if actorKey == anonymousActorKey {
		return s.anonymousActorQueryLimit
	}
	return s.perActorQueryLimit
}

func (s *windowShard) snapshot(
	now time.Time,
	windowSize time.Duration,
	perActorQueryLimit int64,
	anonymousActorQueryLimit int64,
) map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneLocked(now, windowSize)

	snapshot := make(map[string]int64)
	for queryActor, count := range s.actorTotals {
		snapshot[queryActor.query] += actorContribution(
			count,
			queryActor.actor,
			perActorQueryLimit,
			anonymousActorQueryLimit,
		)
	}
	return snapshot
}

func (s *windowShard) pruneLocked(now time.Time, windowSize time.Duration) {
	cutoffSecond := now.Add(-windowSize).Unix()
	for bucketSecond, bucket := range s.buckets {
		if bucketSecond >= cutoffSecond {
			continue
		}

		for queryActor, count := range bucket.actorCounts {
			nextCount := s.actorTotals[queryActor] - count
			if nextCount <= 0 {
				delete(s.actorTotals, queryActor)
				continue
			}
			s.actorTotals[queryActor] = nextCount
		}
		delete(s.buckets, bucketSecond)
	}
}

func actorContribution(count int64, actorKey string, perActorQueryLimit int64, anonymousActorQueryLimit int64) int64 {
	limit := perActorQueryLimit
	if actorKey == anonymousActorKey {
		limit = anonymousActorQueryLimit
	}
	if count < limit {
		return count
	}
	return limit
}

func stringHash(value string) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)

	hash := uint64(offset64)
	for i := 0; i < len(value); i++ {
		hash ^= uint64(value[i])
		hash *= prime64
	}
	return hash
}
