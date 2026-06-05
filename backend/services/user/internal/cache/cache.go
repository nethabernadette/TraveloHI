// Package cache wraps gomemcache with the one access pattern user-service
// needs: read-through caching of full profile rows by user_id, invalidated
// on every write. A nil *Cache means caching is disabled.
package cache

import (
	"errors"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

type Cache struct {
	mc *memcache.Client
}

func New(addr string) *Cache {
	if addr == "" {
		return nil
	}
	mc := memcache.New(addr)
	mc.Timeout = 200 * time.Millisecond
	return &Cache{mc: mc}
}

func (c *Cache) Get(key string) ([]byte, bool, error) {
	if c == nil || c.mc == nil {
		return nil, false, nil
	}
	item, err := c.mc.Get(key)
	if err != nil {
		if errors.Is(err, memcache.ErrCacheMiss) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return item.Value, true, nil
}

func (c *Cache) Set(key string, value []byte, ttl time.Duration) error {
	if c == nil || c.mc == nil {
		return nil
	}
	return c.mc.Set(&memcache.Item{Key: key, Value: value, Expiration: int32(ttl.Seconds())})
}

func (c *Cache) Delete(key string) error {
	if c == nil || c.mc == nil {
		return nil
	}
	if err := c.mc.Delete(key); err != nil && !errors.Is(err, memcache.ErrCacheMiss) {
		return err
	}
	return nil
}
