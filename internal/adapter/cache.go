package adapter

import (
	"context"
	"sync"
	"time"
)

type CacheEntry struct {
	Value     any
	ExpiresAt time.Time
}
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]CacheEntry
	ttl   time.Duration
}

func NewMemoryCache(ttl time.Duration) *MemoryCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &MemoryCache{items: map[string]CacheEntry{}, ttl: ttl}
}
func (c *MemoryCache) Get(ctx context.Context, key string) (any, bool) {
	select {
	case <-ctx.Done():
		return nil, false
	default:
	}
	c.mu.RLock()
	v, ok := c.items[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(v.ExpiresAt) {
		if ok {
			c.Delete(ctx, key)
		}
		return nil, false
	}
	return v.Value, true
}
func (c *MemoryCache) Set(ctx context.Context, key string, v any) {
	select {
	case <-ctx.Done():
		return
	default:
	}
	c.mu.Lock()
	c.items[key] = CacheEntry{Value: v, ExpiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}
func (c *MemoryCache) Delete(ctx context.Context, key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}
func (c *MemoryCache) Clear(ctx context.Context) {
	c.mu.Lock()
	c.items = map[string]CacheEntry{}
	c.mu.Unlock()
}
func (c *MemoryCache) Size() int { c.mu.RLock(); defer c.mu.RUnlock(); return len(c.items) }

type Lock struct{ mu sync.Mutex }

func (l *Lock) Acquire(ctx context.Context) error {
	done := make(chan struct{})
	go func() { l.mu.Lock(); close(done) }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}
func (l *Lock) Release() { l.mu.Unlock() }
