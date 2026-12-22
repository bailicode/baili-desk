// Package memcache provides a lightweight, zero-goroutine generic in-memory
// LRU cache with optional per-entry TTL and byte/entry budgets.
//
// Designed for desktop workloads where third-party caches (ristretto, bigcache,
// go-cache) either pre-allocate megabytes of arenas or spawn background janitor
// goroutines.
package memcache

import (
	"container/list"
	"sync"
	"time"
)

// Options configures a Cache instance. Zero values disable the corresponding limit.
type Options struct {
	MaxBytes   int64
	MaxEntries int
	Now        func() time.Time
}

type entry[K comparable, V any] struct {
	key       K
	value     V
	size      int64
	expiresAt time.Time // zero means no expiry
}

// Cache is a goroutine-safe generic LRU+TTL cache with byte-budget eviction.
// It spawns zero background goroutines; expired entries are evicted lazily on
// Get or explicitly via PruneExpired.
type Cache[K comparable, V any] struct {
	mu         sync.Mutex
	maxBytes   int64
	maxEntries int
	nowFn      func() time.Time

	ll    *list.List
	items map[K]*list.Element
	bytes int64
}

// New constructs a new Cache with the given options.
func New[K comparable, V any](opts Options) *Cache[K, V] {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Cache[K, V]{
		maxBytes:   opts.MaxBytes,
		maxEntries: opts.MaxEntries,
		nowFn:      nowFn,
		ll:         list.New(),
		items:      make(map[K]*list.Element),
	}
}

// Get returns the value for key if present and not expired.
// Expired entries are removed immediately.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	ent := el.Value.(*entry[K, V])
	if !ent.expiresAt.IsZero() && c.nowFn().After(ent.expiresAt) {
		c.removeElementLocked(el)
		var zero V
		return zero, false
	}
	c.ll.MoveToFront(el)
	return ent.value, true
}

// GetStale returns the value for key even if its TTL has elapsed, along with
// fresh=false so callers supporting stale-while-revalidate can still use it.
// Expired entries are kept until evicted by capacity limits or Clear().
func (c *Cache[K, V]) GetStale(key K) (value V, fresh bool, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, exists := c.items[key]
	if !exists {
		var zero V
		return zero, false, false
	}
	ent := el.Value.(*entry[K, V])
	c.ll.MoveToFront(el)
	isFresh := ent.expiresAt.IsZero() || !c.nowFn().After(ent.expiresAt)
	return ent.value, isFresh, true
}

// Put inserts or updates key with an estimated byte size and TTL (ttl <= 0 means no expiry).
// If MaxBytes > 0 and sizeBytes > MaxBytes, any existing entry for key is removed
// and the oversized value is not stored.
func (c *Cache[K, V]) Put(key K, value V, sizeBytes int64, ttl time.Duration) {
	if sizeBytes < 0 {
		sizeBytes = 0
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.maxBytes > 0 && sizeBytes > c.maxBytes {
		if el, ok := c.items[key]; ok {
			c.removeElementLocked(el)
		}
		return
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = c.nowFn().Add(ttl)
	}

	if el, ok := c.items[key]; ok {
		ent := el.Value.(*entry[K, V])
		c.bytes -= ent.size
		ent.value = value
		ent.size = sizeBytes
		ent.expiresAt = expiresAt
		c.bytes += sizeBytes
		c.ll.MoveToFront(el)
	} else {
		ent := &entry[K, V]{
			key:       key,
			value:     value,
			size:      sizeBytes,
			expiresAt: expiresAt,
		}
		el = c.ll.PushFront(ent)
		c.items[key] = el
		c.bytes += sizeBytes
	}

	c.evictLocked()
}

// Delete removes key from the cache if present.
func (c *Cache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.removeElementLocked(el)
	}
}

// PruneExpired removes all expired entries and returns how many were dropped.
func (c *Cache[K, V]) PruneExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.nowFn()
	removed := 0
	for el := c.ll.Back(); el != nil; {
		prev := el.Prev()
		ent := el.Value.(*entry[K, V])
		if !ent.expiresAt.IsZero() && now.After(ent.expiresAt) {
			c.removeElementLocked(el)
			removed++
		}
		el = prev
	}
	return removed
}

// Clear drops every entry and resets internal containers so values become
// immediately eligible for garbage collection.
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ll = list.New()
	c.items = make(map[K]*list.Element)
	c.bytes = 0
}

// Len returns the number of entries currently stored.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// Bytes returns the total accounted byte size of entries currently stored.
func (c *Cache[K, V]) Bytes() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bytes
}

func (c *Cache[K, V]) removeElementLocked(el *list.Element) {
	ent := el.Value.(*entry[K, V])
	delete(c.items, ent.key)
	c.ll.Remove(el)
	c.bytes -= ent.size
	if c.bytes < 0 {
		c.bytes = 0
	}
}

func (c *Cache[K, V]) evictLocked() {
	for {
		overEntries := c.maxEntries > 0 && len(c.items) > c.maxEntries
		overBytes := c.maxBytes > 0 && c.bytes > c.maxBytes
		if !overEntries && !overBytes {
			return
		}
		tail := c.ll.Back()
		if tail == nil {
			return
		}
		c.removeElementLocked(tail)
	}
}
