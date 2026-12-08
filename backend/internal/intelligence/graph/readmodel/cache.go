package readmodel

import (
	"container/list"
	"sync"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type cacheKey struct {
	projectID        id.UUID
	graphRevision    int64
	readModelVersion int
}

type cacheEntry struct {
	key      cacheKey
	snapshot *Snapshot
}

type CacheStats struct {
	Hits      uint64 `json:"hits"`
	Misses    uint64 `json:"misses"`
	Evictions uint64 `json:"evictions"`
	Entries   int    `json:"entries"`
	Capacity  int    `json:"capacity"`
}

type Cache struct {
	mu sync.Mutex

	capacity int
	entries  map[cacheKey]*list.Element
	order    *list.List

	hits      uint64
	misses    uint64
	evictions uint64
}

func NewCache(capacity int) (*Cache, error) {
	if capacity < 1 {
		return nil, ErrInvalidCacheCapacity
	}

	return &Cache{
		capacity: capacity,
		entries:  make(map[cacheKey]*list.Element, capacity),
		order:    list.New(),
	}, nil
}

func (cache *Cache) Get(
	projectID id.UUID,
	graphRevision int64,
) (*Snapshot, bool) {
	if cache == nil || projectID.IsZero() || graphRevision < 1 {
		return nil, false
	}

	key := cacheKey{
		projectID:        projectID,
		graphRevision:    graphRevision,
		readModelVersion: ReadModelVersion,
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	element, exists := cache.entries[key]

	if !exists {
		cache.misses++
		return nil, false
	}

	cache.order.MoveToFront(element)

	entry := element.Value.(*cacheEntry)
	cache.hits++

	return entry.snapshot.Clone(), true
}

func (cache *Cache) Put(snapshot *Snapshot) error {
	if cache == nil ||
		snapshot == nil ||
		snapshot.ProjectID.IsZero() ||
		snapshot.GraphRevision < 1 ||
		snapshot.ReadModelVersion != ReadModelVersion ||
		snapshot.Graph == nil {
		return ErrInvalidReadModel
	}

	key := cacheKey{
		projectID:        snapshot.ProjectID,
		graphRevision:    snapshot.GraphRevision,
		readModelVersion: snapshot.ReadModelVersion,
	}

	entry := &cacheEntry{
		key:      key,
		snapshot: snapshot.Clone(),
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	if existing, exists := cache.entries[key]; exists {
		existing.Value = entry
		cache.order.MoveToFront(existing)
		return nil
	}

	element := cache.order.PushFront(entry)
	cache.entries[key] = element

	for cache.order.Len() > cache.capacity {
		cache.evictOldest()
	}

	return nil
}

func (cache *Cache) InvalidateProject(projectID id.UUID) {
	if cache == nil || projectID.IsZero() {
		return
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	for key, element := range cache.entries {
		if key.projectID == projectID {
			cache.order.Remove(element)
			delete(cache.entries, key)
		}
	}
}

func (cache *Cache) Clear() {
	if cache == nil {
		return
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	cache.entries = make(map[cacheKey]*list.Element, cache.capacity)
	cache.order.Init()
}

func (cache *Cache) Stats() CacheStats {
	if cache == nil {
		return CacheStats{}
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	return CacheStats{
		Hits:      cache.hits,
		Misses:    cache.misses,
		Evictions: cache.evictions,
		Entries:   len(cache.entries),
		Capacity:  cache.capacity,
	}
}

func (cache *Cache) evictOldest() {
	element := cache.order.Back()
	if element == nil {
		return
	}

	entry := element.Value.(*cacheEntry)

	delete(cache.entries, entry.key)
	cache.order.Remove(element)

	cache.evictions++
}
