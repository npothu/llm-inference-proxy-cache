package cache

import (
	"sync"
	"sync/atomic"
)

type MemoryCache struct {
	table     map[uint64]CacheEntry
	lock      sync.RWMutex
	misses    atomic.Int64
	hits      atomic.Int64
	bytesUsed atomic.Int64
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{table: make(map[uint64]CacheEntry)}
}

func (cache *MemoryCache) Get(key uint64) (CacheEntry, bool) {
	cache.lock.RLock()
	entry, err := cache.table[key]
	cache.lock.RUnlock()

	if !err {
		cache.misses.Add(1)
		return CacheEntry{}, false
	}

	cache.hits.Add(1)

	// Have to clone headers, since we have writers modifying the headers & don't wanna cause
	// read / write panic
	entry.Header = entry.Header.Clone()
	return entry, true
}

func (cache *MemoryCache) Set(key uint64, entry CacheEntry) {
	bodyCopy := make([]byte, len(entry.Body))
	copy(bodyCopy, entry.Body)

	entry.Body = bodyCopy
	entry.Header = entry.Header.Clone()

	entry.Size = estimateSize(entry)

	cache.lock.Lock()

	// check if old entry, need to know its size if we replacing
	if old, exists := cache.table[key]; exists {
		cache.bytesUsed.Add(entry.Size - old.Size)
	} else {
		cache.bytesUsed.Add(entry.Size)
	}
	cache.table[key] = entry
	cache.lock.Unlock()
}

func (cache *MemoryCache) Delete(key uint64) {
	cache.lock.Lock()
	if old, exists := cache.table[key]; exists {
		delete(cache.table, key)
		cache.bytesUsed.Add(-old.Size)
	}
	cache.lock.Unlock()
}

func estimateSize(entry CacheEntry) int64 {
	size := int64(len(entry.Body))
	for k, vals := range entry.Header {
		size += int64(len(k))
		for _, v := range vals {
			size += int64(len(v))
		}
	}
	return size
}

func (c *MemoryCache) Stats() Stats {
	c.lock.RLock()
	items := int64(len(c.table))
	c.lock.RUnlock()

	return Stats{
		Hits:      c.hits.Load(),
		Misses:    c.misses.Load(),
		Items:     items,
		BytesUsed: c.bytesUsed.Load(),
	}
}
