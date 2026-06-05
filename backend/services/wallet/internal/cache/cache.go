// Package cache wraps gomemcache; we use it to cache the per-user balance
// scalar so GetBalance doesn't need to SUM the ledger on every call.
package cache

import (
	"errors"
	"strconv"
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

func (c *Cache) SetInt(key string, n int64, ttl time.Duration) error {
	return c.Set(key, []byte(strconv.FormatInt(n, 10)), ttl)
}
