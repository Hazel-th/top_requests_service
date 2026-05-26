package top

import (
	"sort"
	"sync"
)

type StopList struct {
	mu        sync.RWMutex
	items     map[string]struct{}
	validator StopListValidator
}

func NewStopList() *StopList {
	return &StopList{
		items:     make(map[string]struct{}),
		validator: NewStopListValidator(),
	}
}

func (s *StopList) Add(query string) (string, error) {
	normalized, err := s.validator.NormalizeAndValidate(query)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[normalized] = struct{}{}
	return normalized, nil
}

func (s *StopList) Remove(query string) (string, error) {
	normalized, err := s.validator.NormalizeAndValidate(query)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.items, normalized)
	return normalized, nil
}

func (s *StopList) Snapshot() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]string, 0, len(s.items))
	for query := range s.items {
		items = append(items, query)
	}
	sort.Strings(items)
	return items
}

func (s *StopList) ContainsNormalized(query string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.items[query]
	return exists
}

func (s *StopList) FilterSnapshot(snapshot map[string]int64) map[string]int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make(map[string]int64, len(snapshot))
	for query, count := range snapshot {
		if _, blocked := s.items[query]; blocked {
			continue
		}
		filtered[query] = count
	}
	return filtered
}
