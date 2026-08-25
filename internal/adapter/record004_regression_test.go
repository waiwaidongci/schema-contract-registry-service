package adapter

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestCanceledLockWaiterDoesNotStealLock(t *testing.T) {
	var lock Lock
	if err := lock.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := lock.Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiter error=%v", err)
	}
	lock.Release()
	time.Sleep(20 * time.Millisecond)
	nextCtx, nextCancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer nextCancel()
	if err := lock.Acquire(nextCtx); err != nil {
		t.Fatalf("canceled waiter stole the lock: %v", err)
	}
	lock.Release()
}

func TestCacheSetCopiesCompositeValue(t *testing.T) {
	cache := NewMemoryCache(time.Minute)
	labels := []string{"stable"}
	value := map[string]any{"labels": labels}
	cache.Set(context.Background(), "schema", value)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 2000; i++ {
			labels[0] = "caller"
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 2000; i++ {
			got, _ := cache.Get(context.Background(), "schema")
			if got.(map[string]any)["labels"].([]string)[0] != "stable" {
				t.Error("stored cache value changed through caller input")
				return
			}
		}
	}()
	close(start)
	wg.Wait()
}

func TestCacheGetReturnsCompositeSnapshot(t *testing.T) {
	cache := NewMemoryCache(time.Minute)
	cache.Set(context.Background(), "schema", map[string]any{"meta": map[string]any{"owner": "alpha"}})
	first, _ := cache.Get(context.Background(), "schema")
	first.(map[string]any)["meta"].(map[string]any)["owner"] = "beta"
	second, _ := cache.Get(context.Background(), "schema")
	if got := second.(map[string]any)["meta"].(map[string]any)["owner"]; got != "alpha" {
		t.Fatalf("cached value changed through read snapshot: %v", got)
	}
}

func TestCanceledDeleteLeavesEntryUntouched(t *testing.T) {
	cache := NewMemoryCache(time.Minute)
	cache.Set(context.Background(), "schema", "value")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cache.Delete(ctx, "schema")
	if _, ok := cache.Get(context.Background(), "schema"); !ok {
		t.Fatal("canceled delete removed cache entry")
	}
}

func TestCanceledClearLeavesEntriesUntouched(t *testing.T) {
	cache := NewMemoryCache(time.Minute)
	cache.Set(context.Background(), "one", 1)
	cache.Set(context.Background(), "two", 2)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cache.Clear(ctx)
	if got := cache.Size(); got != 2 {
		t.Fatalf("canceled clear changed size to %d", got)
	}
}
