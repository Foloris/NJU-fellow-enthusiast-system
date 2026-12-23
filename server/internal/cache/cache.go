package cache

import (
	"context"
	"math"
	"strconv"
	"sync"
	"time"
)

// Store is the minimal key-value abstraction used by the service layer.
// Redis is the production implementation; MemoryStore and NoopStore make
// tests and single-node deployments independent from an external Redis.
type Store interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, val string, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
	Incr(ctx context.Context, key string) (int64, error)
}

// RateLimiter implements a sliding-window limiter. retryAfter is in seconds.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, retryAfter int, err error)
}

// NoopStore is used when REDIS_ADDR is empty. It never caches anything so the
// application behaves exactly as before, directly reading MySQL.
type NoopStore struct{}

func (NoopStore) Get(context.Context, string) (string, bool, error) { return "", false, nil }
func (NoopStore) Set(context.Context, string, string, time.Duration) error {
	return nil
}
func (NoopStore) Del(context.Context, ...string) error { return nil }
func (NoopStore) Incr(context.Context, string) (int64, error) {
	return 1, nil
}

type memoryEntry struct {
	value     string
	expiresAt time.Time
}

// MemoryStore is an in-process Store useful for tests and local fallbacks.
type MemoryStore struct {
	mu   sync.Mutex
	data map[string]memoryEntry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]memoryEntry)}
}

func (m *MemoryStore) Get(_ context.Context, key string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.data[key]
	if !ok {
		return "", false, nil
	}
	if !entry.expiresAt.IsZero() && !time.Now().Before(entry.expiresAt) {
		delete(m.data, key)
		return "", false, nil
	}
	return entry.value, true, nil
}

func (m *MemoryStore) Set(_ context.Context, key, val string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var expires time.Time
	if ttl > 0 {
		expires = time.Now().Add(ttl)
	}
	m.data[key] = memoryEntry{value: val, expiresAt: expires}
	return nil
}

func (m *MemoryStore) Del(_ context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, key := range keys {
		delete(m.data, key)
	}
	return nil
}

func (m *MemoryStore) Incr(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.data[key]
	var current int64
	if ok {
		if !entry.expiresAt.IsZero() && !time.Now().Before(entry.expiresAt) {
			entry = memoryEntry{}
			ok = false
		} else {
			current, _ = strconv.ParseInt(entry.value, 10, 64)
		}
	}
	current++
	if ok {
		entry.value = strconv.FormatInt(current, 10)
		m.data[key] = entry
	} else {
		m.data[key] = memoryEntry{value: strconv.FormatInt(current, 10)}
	}
	return current, nil
}

// MemoryLimiter is an in-process sliding-window limiter. It is used when no
// Redis instance is configured, keeping login/register throttling functional
// on a single node without any external dependency.
type MemoryLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func NewMemoryLimiter() *MemoryLimiter {
	return &MemoryLimiter{hits: make(map[string][]time.Time)}
}

func (m *MemoryLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, int, error) {
	if limit <= 0 || window <= 0 {
		return true, 0, nil
	}
	now := time.Now()
	cutoff := now.Add(-window)

	m.mu.Lock()
	defer m.mu.Unlock()
	entries := m.hits[key]
	start := 0
	for start < len(entries) && !entries[start].After(cutoff) {
		start++
	}
	if start > 0 {
		entries = append([]time.Time(nil), entries[start:]...)
	}
	if len(entries) >= limit {
		retry := int(math.Ceil(entries[0].Add(window).Sub(now).Seconds()))
		if retry < 1 {
			retry = 1
		}
		m.hits[key] = entries
		return false, retry, nil
	}
	entries = append(entries, now)
	m.hits[key] = entries
	if len(m.hits) > 4096 {
		for k, v := range m.hits {
			if len(v) == 0 || !v[len(v)-1].After(cutoff) {
				delete(m.hits, k)
			}
		}
	}
	return true, 0, nil
}
