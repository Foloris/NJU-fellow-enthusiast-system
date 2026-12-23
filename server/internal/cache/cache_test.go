package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStoreGetSetDelIncr(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	if _, ok, err := store.Get(ctx, "missing"); err != nil || ok {
		t.Fatalf("missing key: ok=%v err=%v", ok, err)
	}
	if err := store.Set(ctx, "key", "value", time.Minute); err != nil {
		t.Fatal(err)
	}
	if value, ok, err := store.Get(ctx, "key"); err != nil || !ok || value != "value" {
		t.Fatalf("get=%q ok=%v err=%v", value, ok, err)
	}
	if n, err := store.Incr(ctx, "ver"); err != nil || n != 1 {
		t.Fatalf("incr1=%d err=%v", n, err)
	}
	if n, err := store.Incr(ctx, "ver"); err != nil || n != 2 {
		t.Fatalf("incr2=%d err=%v", n, err)
	}
	if err := store.Set(ctx, "short", "v", 15*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	if _, ok, _ := store.Get(ctx, "short"); ok {
		t.Fatal("expired key still present")
	}
	if err := store.Del(ctx, "key"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := store.Get(ctx, "key"); ok {
		t.Fatal("deleted key still present")
	}
}

func TestNoopStoreIsDisabled(t *testing.T) {
	ctx := context.Background()
	var store NoopStore
	if err := store.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Get(ctx, "k"); err != nil || ok {
		t.Fatalf("noop store should never hit: ok=%v err=%v", ok, err)
	}
	if err := store.Del(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	if n, err := store.Incr(ctx, "k"); err != nil || n != 1 {
		t.Fatalf("noop incr=%d err=%v", n, err)
	}
}

func TestMemoryLimiterSlidingWindow(t *testing.T) {
	ctx := context.Background()
	limiter := NewMemoryLimiter()
	window := 120 * time.Millisecond
	for i := 0; i < 2; i++ {
		allowed, retry, err := limiter.Allow(ctx, "ip:login", 2, window)
		if err != nil || !allowed || retry != 0 {
			t.Fatalf("request %d: allowed=%v retry=%d err=%v", i, allowed, retry, err)
		}
	}
	allowed, retry, err := limiter.Allow(ctx, "ip:login", 2, window)
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("third request should be rejected")
	}
	if retry <= 0 {
		t.Fatalf("retryAfter must be positive, got %d", retry)
	}
	// Another key (other IP / route) is independent.
	if allowed, _, err := limiter.Allow(ctx, "ip:register", 2, window); err != nil || !allowed {
		t.Fatalf("separate key should be allowed: %v %v", allowed, err)
	}
	// After the window passes, the oldest entries expire and requests succeed again.
	time.Sleep(window + 30*time.Millisecond)
	if allowed, retry, err := limiter.Allow(ctx, "ip:login", 2, window); err != nil || !allowed {
		t.Fatalf("after window: allowed=%v retry=%d err=%v", allowed, retry, err)
	}
}
