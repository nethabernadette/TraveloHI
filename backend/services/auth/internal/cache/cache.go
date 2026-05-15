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

func New(address string) *Cache {
	if address == "" {
		return nil
	}

	mc := memcache.New(address)
	mc.Timeout = 200 * time.Millisecond
	return &Cache{mc: mc}
}

func (cache *Cache) IncrementWithTTL(key string, ttl time.Duration) (int64, error) {
	if cache == nil || cache.mc == nil {
		return 0, nil
	}

	num, err := cache.mc.Increment(key, 1)
	if err == nil {
		return int64(num), nil
	}

	if !errors.Is(err, memcache.ErrCacheMiss) {
		return 0, err
	}

	if err := cache.mc.Set(&memcache.Item{
		Key: key,
		Value: []byte("1"),
		Expiration: int32(ttl.Seconds()),
	}); err != nil {
		return 0, err
	}

	return 1, nil
}

func (cache *Cache) Get(key string) ([]byte, bool, error){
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

	return cache.mc.Set(&memcache.Item{
		Key: key,
		Value: value,
		Expiration: int32(ttl.Seconds()),
	})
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

func (cache *Cache) GetInt(key string) (int64, bool, error) {
	raw, ok, err := cache.Get(key)
	if err != nil || !ok {
		return 0, ok, err
	}

	num, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return 0, true, err
	}
	return num, true, nil
}