package top

import (
	"sync/atomic"
	"time"

	"top_req_service/internal/domain"
)

type CachedTop struct {
	Items       []domain.TopItem
	GeneratedAt time.Time
}

type TopCache struct {
	value atomic.Value
}

func NewTopCache() *TopCache {
	cache := &TopCache{}
	cache.value.Store(CachedTop{})
	return cache
}

func (c *TopCache) Set(items []domain.TopItem, generatedAt time.Time) {
	c.value.Store(CachedTop{
		Items:       cloneTopItems(items),
		GeneratedAt: generatedAt,
	})
}

func (c *TopCache) Get(limit int) CachedTop {
	cached := c.value.Load().(CachedTop)
	if limit <= 0 || len(cached.Items) == 0 {
		return CachedTop{GeneratedAt: cached.GeneratedAt}
	}
	if limit > len(cached.Items) {
		limit = len(cached.Items)
	}

	return CachedTop{
		Items:       cloneTopItems(cached.Items[:limit]),
		GeneratedAt: cached.GeneratedAt,
	}
}

func cloneTopItems(items []domain.TopItem) []domain.TopItem {
	if len(items) == 0 {
		return nil
	}

	cloned := make([]domain.TopItem, len(items))
	copy(cloned, items)
	return cloned
}
