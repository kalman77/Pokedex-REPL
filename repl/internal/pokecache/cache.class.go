package pokecache

import (
	"sync"
	"time"
)

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		cachedData: make(map[string]cacheEntry),
		gaurd:      &sync.Mutex{},
	}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.gaurd.Lock()
	defer c.gaurd.Unlock()
	c.cachedData[key] = cacheEntry{
		createdAt: time.Now().UTC(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.gaurd.Lock()
	defer c.gaurd.Unlock()

	var val []byte = nil
	entry, ok := c.cachedData[key]

	if ok {
		val = entry.val
	}

	return val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now().UTC(), interval)
	}
}

func (c *Cache) reap(now time.Time, lastInterval time.Duration) {
	c.gaurd.Lock()
	defer c.gaurd.Unlock()

	// Delete all the cache entries that are older than the last interval occurence
	for key, value := range c.cachedData {
		if value.createdAt.Before(now.Add(-lastInterval)) {
			delete(c.cachedData, key)
		}
	}
}
