// Package cache wraps gomemcache for search-service's popular-terms cache.
package cache

import (
	"errors"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

type Cache struct{ mc *memcache.Client }

func New(addr string) *Cache {
	if addr == "" {
		return nil
	}
	mc := memcache.New(addr)
	mc.Timeout = 200 * time.Millisecond
	return &Cache{mc: mc}
}

func (cache *Cache) Get(key string) ([]byte, bool, error) {
	if cache == nil || cache.mc == nil {
		return nil, false, nil
	}
	item, err := cache.mc.Get(key)
	if err != nil {
		if errors.Is(err, memcache.ErrCacheMiss) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return item.Value, true, nil
}

func (cache *Cache) Set(key string, value []byte, ttl time.Duration) error {
	if cache == nil || cache.mc == nil {
		return nil
	}
	return cache.mc.Set(&memcache.Item{Key: key, Value: value, Expiration: int32(ttl.Seconds())})
}

func (cache *Cache) Delete(key string) error {
	if cache == nil || cache.mc == nil {
		return nil
	}
	if err := cache.mc.Delete(key); err != nil && !errors.Is(err, memcache.ErrCacheMiss) {
		return err
	}
	return nil
}
