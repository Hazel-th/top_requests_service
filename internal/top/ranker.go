package top

import (
	"container/heap"
	"runtime"
	"sort"
	"sync"

	"top_req_service/internal/domain"
)

const defaultRankerParallelThreshold = 4096

type Ranker struct {
	workers           int
	parallelThreshold int
}

func NewRanker() *Ranker {
	return newRanker(runtime.GOMAXPROCS(0), defaultRankerParallelThreshold)
}

func newRanker(workers, parallelThreshold int) *Ranker {
	if workers < 1 {
		workers = 1
	}
	if parallelThreshold < 1 {
		parallelThreshold = defaultRankerParallelThreshold
	}

	return &Ranker{
		workers:           workers,
		parallelThreshold: parallelThreshold,
	}
}

func (r *Ranker) Top(counts map[string]int64, limit int) []domain.TopItem {
	if limit <= 0 || len(counts) == 0 {
		return nil
	}

	items := make([]domain.TopItem, 0, len(counts))
	for query, count := range counts {
		if count <= 0 {
			continue
		}
		items = append(items, domain.TopItem{Query: query, Count: count})
	}

	if len(items) == 0 {
		return nil
	}
	if len(items) < r.parallelThreshold || r.workers == 1 {
		return topK(items, limit)
	}

	return r.topParallel(items, limit)
}

func (r *Ranker) topParallel(items []domain.TopItem, limit int) []domain.TopItem {
	workerCount := min(r.workers, len(items))
	chunkSize := (len(items) + workerCount - 1) / workerCount
	localTops := make([][]domain.TopItem, workerCount)

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for workerID := 0; workerID < workerCount; workerID++ {
		start := workerID * chunkSize
		end := min(start+chunkSize, len(items))

		go func(workerID, start, end int) {
			defer wg.Done()
			localTops[workerID] = topK(items[start:end], limit)
		}(workerID, start, end)
	}
	wg.Wait()

	merged := make([]domain.TopItem, 0, workerCount*limit)
	for _, localTop := range localTops {
		merged = append(merged, localTop...)
	}

	return topK(merged, limit)
}

func topK(items []domain.TopItem, limit int) []domain.TopItem {
	if limit <= 0 || len(items) == 0 {
		return nil
	}
	if len(items) <= limit {
		result := cloneTopItems(items)
		sortTopItems(result)
		return result
	}

	candidates := make(topItemHeap, 0, limit)
	heap.Init(&candidates)

	for _, item := range items {
		if len(candidates) < limit {
			heap.Push(&candidates, item)
			continue
		}
		if betterTopItem(item, candidates[0]) {
			candidates[0] = item
			heap.Fix(&candidates, 0)
		}
	}

	result := make([]domain.TopItem, len(candidates))
	copy(result, candidates)
	sortTopItems(result)
	return result
}

func sortTopItems(items []domain.TopItem) {
	sort.Slice(items, func(i, j int) bool {
		return betterTopItem(items[i], items[j])
	})
}

func betterTopItem(left, right domain.TopItem) bool {
	if left.Count == right.Count {
		return left.Query < right.Query
	}
	return left.Count > right.Count
}

func worseTopItem(left, right domain.TopItem) bool {
	if left.Count == right.Count {
		return left.Query > right.Query
	}
	return left.Count < right.Count
}

type topItemHeap []domain.TopItem

func (h topItemHeap) Len() int {
	return len(h)
}

func (h topItemHeap) Less(i, j int) bool {
	return worseTopItem(h[i], h[j])
}

func (h topItemHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *topItemHeap) Push(x any) {
	*h = append(*h, x.(domain.TopItem))
}

func (h *topItemHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
