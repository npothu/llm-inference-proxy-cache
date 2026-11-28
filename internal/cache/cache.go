package cache

import (
	"net/http"

	"github.com/cespare/xxhash/v2"
)

type CacheStatusCode int
type CachePolicy int

const (
	Dirty CacheStatusCode = iota
)

const (
	LRU CachePolicy = iota
	SIEVE
)

type CacheEntry struct {
	Status CacheStatusCode
	Body   []byte
	Header http.Header
	Size   int64
}

type Stats struct {
	Hits      int64
	Misses    int64
	Items     int64
	BytesUsed int64
}

type Store interface {
	Get(key uint64) (CacheEntry, bool)
	Set(key uint64, entry CacheEntry)
	Delete(key uint64)
	Stats() Stats
}

func HashKey(path string, body []byte) uint64 {
	h := xxhash.New()
	_, _ = h.WriteString(path)
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(body)
	return h.Sum64()
}
