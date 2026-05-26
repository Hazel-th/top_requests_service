package top

import (
	"context"
	"time"
)

type SnapshotRefresher struct {
	window   *WindowStore
	ranker   *Ranker
	cache    *TopCache
	stopList *StopList
	maxTop   int
	now      NowFunc
}

func NewSnapshotRefresher(window *WindowStore, ranker *Ranker, cache *TopCache, stopList *StopList, maxTop int, now NowFunc) *SnapshotRefresher {
	if now == nil {
		now = time.Now
	}

	return &SnapshotRefresher{
		window:   window,
		ranker:   ranker,
		cache:    cache,
		stopList: stopList,
		maxTop:   maxTop,
		now:      now,
	}
}

func (r *SnapshotRefresher) RefreshOnce() {
	now := r.now()
	snapshot := r.window.Snapshot(now)
	if r.stopList != nil {
		snapshot = r.stopList.FilterSnapshot(snapshot)
	}
	items := r.ranker.Top(snapshot, r.maxTop)
	r.cache.Set(items, now)
}

func (r *SnapshotRefresher) Run(ctx context.Context, interval time.Duration) {
	r.RefreshOnce()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.RefreshOnce()
		}
	}
}
