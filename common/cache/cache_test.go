package cache

import (
	"sync"
	"testing"
	"time"
)

func TestCacheGetSetAndExpiry(t *testing.T) {
	c := New[string, string]()

	if _, ok := c.Get("missing"); ok {
		t.Fatal("expected missing key to return false")
	}

	c.Set("k", "v", 30*time.Millisecond)
	val, ok := c.Get("k")
	if !ok || val != "v" {
		t.Fatalf("expected (v, true), got (%q, %v)", val, ok)
	}

	time.Sleep(45 * time.Millisecond)

	if _, ok := c.Get("k"); ok {
		t.Fatal("expected expired key to return false from Get")
	}

	stale, ok := c.GetStale("k")
	if !ok || stale != "v" {
		t.Fatalf("expected stale value (v, true), got (%q, %v)", stale, ok)
	}

	c.Delete("k")
	if _, ok := c.GetStale("k"); ok {
		t.Fatal("expected deleted key to return false from GetStale")
	}
}

func TestCacheConcurrentAccess(t *testing.T) {
	c := New[int, int]()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(n int) {
			defer wg.Done()
			c.Set(n, n*2, time.Minute)
		}(i)
		go func(n int) {
			defer wg.Done()
			_, _ = c.Get(n)
			_, _ = c.GetStale(n)
		}(i)
	}
	wg.Wait()
}
