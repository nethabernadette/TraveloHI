// Package cache wraps gomemcache with the two access patterns auth-service
// needs: a sliding-window login-attempt counter (rate limiting) and a
// read-through banned-email check. A nil *Cache is treated as cache-disabled
// so service code can call methods unconditionally and gracefully degrade
// if Memcached is unreachable at boot.
package cache

import (
	"errors"
	"strconv"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

type Cache struct {
	mc *memcache.Client
}

// New returns nil when addr is empty so callers can disable caching cleanly.
func New(addr string) *Cache {
	if addr == "" {
		return nil
	}
	mc := memcache.New(addr)
	mc.Timeout = 200 * time.Millisecond
	return &Cache{mc: mc}
}

// IncrementWithTTL implements a sliding-window counter:
// increment the key; if it didn't exist, set it to 1 with the given TTL.
func (c *Cache) IncrementWithTTL(key string, ttl time.Duration) (int64, error) {
	if c == nil || c.mc == nil {
		return 0, nil
	}
	n, err := c.mc.Increment(key, 1)
	if err == nil {
		return int64(n), nil
	}
	if !errors.Is(err, memcache.ErrCacheMiss) {
		return 0, err
	}
	if err := c.mc.Set(&memcache.Item{
		Key:        key,
		Value:      []byte("1"),
		Expiration: int32(ttl.Seconds()),
	}); err != nil {
		return 0, err
	}
	return 1, nil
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
	return c.mc.Set(&memcache.Item{
		Key:        key,
		Value:      value,
		Expiration: int32(ttl.Seconds()),
	})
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

func (c *Cache) GetInt(key string) (int64, bool, error) {
	raw, ok, err := c.Get(key)
	if err != nil || !ok {
		return 0, ok, err
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return 0, true, err
	}
	return n, true, nil
}
