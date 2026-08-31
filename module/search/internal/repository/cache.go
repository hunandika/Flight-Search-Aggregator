package repository

import (
	"fmt"
	"sync"
	"time"

	"bookcabin-flight-search/module/search/entity"
)

type cacheEntry struct {
	flights []entity.Flight
	stats   entity.ProviderStats
	expiry  time.Time
}

// ResultCache is an in-process TTL map of aggregated search results.
type ResultCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]cacheEntry
}

func NewCache(ttl time.Duration) *ResultCache {
	if ttl <= 0 {
		return nil
	}
	return &ResultCache{
		ttl:     ttl,
		entries: make(map[string]cacheEntry),
	}
}

func cacheKey(c entity.SearchCriteria) string {
	return fmt.Sprintf("%s|%s|%s|%d|%s", c.Origin, c.Destination, c.DepartureDate, c.Passengers, c.CabinClass)
}

func (c *ResultCache) Get(criteria entity.SearchCriteria) ([]entity.Flight, entity.ProviderStats, bool) {
	if c == nil {
		return nil, entity.ProviderStats{}, false
	}
	key := cacheKey(criteria)
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || time.Now().After(e.expiry) {
		if ok {
			delete(c.entries, key)
		}
		return nil, entity.ProviderStats{}, false
	}
	out := make([]entity.Flight, len(e.flights))
	copy(out, e.flights)
	return out, e.stats, true
}

func (c *ResultCache) Set(criteria entity.SearchCriteria, flights []entity.Flight, stats entity.ProviderStats) {
	if c == nil {
		return
	}
	stored := make([]entity.Flight, len(flights))
	copy(stored, flights)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(criteria)] = cacheEntry{
		flights: stored,
		stats:   stats,
		expiry:  time.Now().Add(c.ttl),
	}
}
