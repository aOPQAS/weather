package weather

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	data  map[string]*CacheEntry
	mutex sync.RWMutex
	ttl   time.Duration
}

type CacheEntry struct {
	Weather   *Weather
	Timestamp time.Time
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		data: make(map[string]*CacheEntry),
		ttl:  ttl,
	}
}

func (c *Cache) Get(city, provider string) *Weather {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	key := c.makeKey(city, provider)
	entry, exists := c.data[key]
	if !exists {
		return nil
	}

	if time.Since(entry.Timestamp) > c.ttl {
		delete(c.data, key)
		return nil
	}

	return entry.Weather
}

func (c *Cache) Set(city, provider string, weather *Weather) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	key := c.makeKey(city, provider)
	c.data[key] = &CacheEntry{
		Weather:   weather,
		Timestamp: time.Now(),
	}
}

func (c *Cache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data = make(map[string]*CacheEntry)
}

func (c *Cache) CleanExpired() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()
	for key, entry := range c.data {
		if now.Sub(entry.Timestamp) > c.ttl {
			delete(c.data, key)
		}
	}
}

func (c *Cache) makeKey(city, provider string) string {
	return fmt.Sprintf("%s:%s", provider, city)
}

func (c *Cache) Size() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return len(c.data)
}
