package pokeapi

import (
	"sync"
	"time"
)

type Cache struct {
	mu    sync.Mutex
	entry map[string]cacheEntry
	inter time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	newCache := &Cache{
		mu:    sync.Mutex{},
		entry: make(map[string]cacheEntry),
		inter: interval,
	}

	go newCache.reapLoop()

	return newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	entry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.entry[key] = entry
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entry[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.inter)
	for {
		<-ticker.C
		c.mu.Lock()
		for k, v := range c.entry {
			if time.Since(v.createdAt) > c.inter {
				delete(c.entry, k)
			}
		}
		c.mu.Unlock()
	}
}
