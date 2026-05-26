package top

import (
	"time"

	"top_req_service/internal/domain"
)

type NowFunc func() time.Time

type Service struct {
	window *WindowStore
	cache  *TopCache
	now    NowFunc
}

func NewService(window *WindowStore, cache *TopCache, now NowFunc) *Service {
	if now == nil {
		now = time.Now
	}

	return &Service{
		window: window,
		cache:  cache,
		now:    now,
	}
}

func (s *Service) Add(event domain.SearchEvent) bool {
	event.Query = NormalizeQuery(event.Query)
	if event.Query == "" {
		return false
	}

	return s.window.Add(event, s.now())
}

func (s *Service) Top(limit int) CachedTop {
	return s.cache.Get(limit)
}
