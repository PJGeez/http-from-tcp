package cache

import (
	"sync"
	"time"
)

type item struct {
	value     []byte
	expiresAt time.Time
}

type CacheManager struct {
	items map[string]item
	mu    sync.RWMutex
}

var defaultCache = NewCacheManager()

func NewCacheManager() *CacheManager {
	cm := &CacheManager{
		items: make(map[string]item),
	}

	//Janitor routine every minute
	go func() {
		for {
			time.Sleep(1 * time.Minute)
			cm.cleanUp()
		}
	}()

	return cm
}

func Default() *CacheManager {
	return defaultCache
}

func (cm *CacheManager) Get(key string) ([]byte, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	it, found := cm.items[key]
	if !found {
		return nil, false
	}

	if time.Now().After(it.expiresAt) {
		return nil, false
	}

	return it.value, true
}

func (cm *CacheManager) Set(key string, value []byte, ttl time.Duration) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.items[key] = item{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

func (cm *CacheManager) cleanUp() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	now := time.Now()
	for k, it := range cm.items {
		if now.After(it.expiresAt) {
			delete(cm.items, k)
		}
	}
}
