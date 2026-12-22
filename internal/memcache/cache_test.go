package memcache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestLRUEntryEviction(t *testing.T) {
	c := New[string, int](Options{MaxEntries: 2})
	c.Put("a", 1, 10, 0)
	c.Put("b", 2, 10, 0)
	// Refresh "a" so "b" becomes LRU.
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected a=1, got %v %v", v, ok)
	}
	c.Put("c", 3, 10, 0)

	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be evicted")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected a=1, got %v %v", v, ok)
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("expected c=3, got %v %v", v, ok)
	}
	if c.Len() != 2 || c.Bytes() != 20 {
		t.Fatalf("unexpected len/bytes: %d/%d", c.Len(), c.Bytes())
	}
}

func TestByteBudgetEvictionAndOversize(t *testing.T) {
	c := New[string, string](Options{MaxBytes: 100, MaxEntries: 10})
	c.Put("k1", "v1", 60, 0)
	c.Put("k2", "v2", 60, 0) // should evict k1
	if _, ok := c.Get("k1"); ok {
		t.Fatal("expected k1 evicted by byte budget")
	}
	if c.Bytes() != 60 {
		t.Fatalf("expected 60 bytes, got %d", c.Bytes())
	}
	// Oversized entry matching existing key removes old entry and skips insert.
	c.Put("k2", "huge", 120, 0)
	if _, ok := c.Get("k2"); ok {
		t.Fatal("expected k2 deleted when overwritten with oversized value")
	}
	if c.Len() != 0 || c.Bytes() != 0 {
		t.Fatalf("expected empty cache, got %d/%d", c.Len(), c.Bytes())
	}
}

func TestTTLExpiryGetVsGetStaleAndPrune(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	c := New[string, string](Options{Now: func() time.Time { return now }})
	c.Put("short", "s", 10, 5*time.Second)
	c.Put("long", "l", 10, 60*time.Second)

	now = now.Add(10 * time.Second)
	v, fresh, ok := c.GetStale("short")
	if !ok || fresh || v != "s" {
		t.Fatalf("expected stale hit for short, got v=%q fresh=%v ok=%v", v, fresh, ok)
	}
	if _, ok := c.Get("short"); ok {
		t.Fatal("expected Get to expire short")
	}
	if c.Len() != 1 {
		t.Fatalf("expected 1 entry left, got %d", c.Len())
	}

	now = now.Add(60 * time.Second)
	if dropped := c.PruneExpired(); dropped != 1 {
		t.Fatalf("expected 1 pruned, got %d", dropped)
	}
	if c.Len() != 0 || c.Bytes() != 0 {
		t.Fatalf("expected empty cache after prune, got %d/%d", c.Len(), c.Bytes())
	}
}

func TestClearAndConcurrency(t *testing.T) {
	c := New[string, int](Options{MaxBytes: 1024, MaxEntries: 64})
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				k := fmt.Sprintf("g%d-%d", id, i%16)
				c.Put(k, i, 16, time.Minute)
				c.Get(k)
				if i%25 == 0 {
					c.PruneExpired()
				}
			}
		}(g)
	}
	wg.Wait()
	c.Clear()
	if c.Len() != 0 || c.Bytes() != 0 {
		t.Fatalf("expected empty cache after Clear, got %d/%d", c.Len(), c.Bytes())
	}
}
