package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	data  map[string]cacheEntry
	mutex *sync.Mutex
}

func (c *Cache) Add(key string, value []byte) {
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}
func (c *Cache) Get(key string) ([]byte, bool) {
	data, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return data.val, true
}

func (c *Cache) readLoop(interval time.Duration) {
	for {
		t := <-time.Tick(interval)
		for i, e := range c.data {
			if e.createdAt.Before(t.Add(-interval)) {
				delete(c.data, i)
			}
		}
	}
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		data:  map[string]cacheEntry{},
		mutex: &sync.Mutex{},
	}

	go cache.readLoop(interval)
	return cache
}
