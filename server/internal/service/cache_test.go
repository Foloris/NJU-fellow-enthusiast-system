package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"campus-fellow/server/internal/cache"
	"campus-fellow/server/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type spyStore struct {
	inner *cache.MemoryStore
	mu    sync.Mutex
	ttls  map[string]time.Duration
}

func newSpyStore() *spyStore {
	return &spyStore{inner: cache.NewMemoryStore(), ttls: make(map[string]time.Duration)}
}

func (s *spyStore) Get(ctx context.Context, key string) (string, bool, error) {
	return s.inner.Get(ctx, key)
}

func (s *spyStore) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	s.mu.Lock()
	s.ttls[key] = ttl
	s.mu.Unlock()
	return s.inner.Set(ctx, key, val, ttl)
}

func (s *spyStore) Del(ctx context.Context, keys ...string) error {
	return s.inner.Del(ctx, keys...)
}

func (s *spyStore) Incr(ctx context.Context, key string) (int64, error) {
	return s.inner.Incr(ctx, key)
}

func (s *spyStore) mateListTTL() (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, ttl := range s.ttls {
		if strings.HasPrefix(key, "mates:list:") {
			return ttl, true
		}
	}
	return 0, false
}

type fakeMates struct {
	calls int
	page  model.Page[model.Mate]
	err   error
}

func (f *fakeMates) Mates(context.Context, int64, model.Filter) (model.Page[model.Mate], error) {
	f.calls++
	return f.page, f.err
}

type failingStore struct{}

func (failingStore) Get(context.Context, string) (string, bool, error) {
	return "", false, errors.New("redis down")
}
func (failingStore) Set(context.Context, string, string, time.Duration) error {
	return errors.New("redis down")
}
func (failingStore) Del(context.Context, ...string) error { return errors.New("redis down") }
func (failingStore) Incr(context.Context, string) (int64, error) {
	return 0, errors.New("redis down")
}

func TestMatesCacheAsideHitBackfillAndInvalidation(t *testing.T) {
	ctx := context.Background()
	contact := "secret-contact"
	lister := &fakeMates{page: model.Page[model.Mate]{
		Items:    []model.Mate{{ID: 1, Title: "周末徒步", Contact: &contact, Author: model.Author{ID: 2}}},
		Total:    1,
		Page:     1,
		PageSize: 12,
	}}
	store := newSpyStore()
	svc := &Service{store: store, mateLister: lister}
	user := model.User{}
	filter := model.Filter{Page: 1, PageSize: 12}

	first, err := svc.Mates(ctx, user, filter)
	if err != nil {
		t.Fatal(err)
	}
	if lister.calls != 1 {
		t.Fatalf("miss should query DB once, calls=%d", lister.calls)
	}
	if len(first.Items) != 1 || first.Items[0].Title != "周末徒步" || first.Items[0].Contact != nil {
		t.Fatalf("unexpected first page: %+v", first)
	}
	ttl, ok := store.mateListTTL()
	if !ok || ttl < 30*time.Second || ttl > 60*time.Second {
		t.Fatalf("list cache ttl=%v ok=%v, want 30-60s", ttl, ok)
	}

	second, err := svc.Mates(ctx, user, filter)
	if err != nil {
		t.Fatal(err)
	}
	if lister.calls != 1 {
		t.Fatalf("cache hit should not query DB, calls=%d", lister.calls)
	}
	if len(second.Items) != 1 || second.Items[0].ID != 1 || second.Items[0].Contact != nil {
		t.Fatalf("unexpected cached page: %+v", second)
	}

	// A write bumps mates:ver, so the next read misses and backfills again.
	svc.invalidateMatesCache(ctx)
	if _, err := svc.Mates(ctx, user, filter); err != nil {
		t.Fatal(err)
	}
	if lister.calls != 2 {
		t.Fatalf("write invalidation should force DB reload, calls=%d", lister.calls)
	}
}

func TestMatesCacheEmptyResultUsesShortTTL(t *testing.T) {
	ctx := context.Background()
	store := newSpyStore()
	svc := &Service{store: store, mateLister: &fakeMates{page: model.Page[model.Mate]{
		Items: []model.Mate{}, Page: 1, PageSize: 12,
	}}}
	if _, err := svc.Mates(ctx, model.User{}, model.Filter{Page: 1, PageSize: 12, Query: "无结果"}); err != nil {
		t.Fatal(err)
	}
	ttl, ok := store.mateListTTL()
	if !ok || ttl <= 0 || ttl > 10*time.Second {
		t.Fatalf("empty list ttl=%v ok=%v, want short 10s TTL", ttl, ok)
	}
}

func TestMatesCacheFallsBackWhenStoreFails(t *testing.T) {
	ctx := context.Background()
	lister := &fakeMates{page: model.Page[model.Mate]{Items: []model.Mate{{ID: 5}}, Total: 1, Page: 1, PageSize: 12}}
	svc := &Service{store: failingStore{}, mateLister: lister}
	page, err := svc.Mates(ctx, model.User{}, model.Filter{Page: 1, PageSize: 12})
	if err != nil {
		t.Fatalf("cache failure must not break main flow: %v", err)
	}
	if lister.calls != 1 || len(page.Items) != 1 || page.Items[0].ID != 5 {
		t.Fatalf("unexpected fallback result: calls=%d page=%+v", lister.calls, page)
	}
}

type fakeAuthRepo struct {
	user    model.User
	lookups int
}

func (f *fakeAuthRepo) UserByID(_ context.Context, id int64) (model.User, error) {
	f.lookups++
	if f.user.ID != id {
		return model.User{}, sql.ErrNoRows
	}
	return f.user, nil
}

func (f *fakeAuthRepo) UpdatePassword(_ context.Context, id int64, hash string) (model.User, error) {
	if f.user.ID != id {
		return model.User{}, sql.ErrNoRows
	}
	f.user.PasswordHash = hash
	f.user.TokenVersion++
	return f.user, nil
}

func TestAuthCacheHitAndInvalidatedByPasswordChange(t *testing.T) {
	ctx := context.Background()
	hash, err := bcrypt.GenerateFromPassword([]byte("OldPass123!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: 7, Username: "alice", Role: "user", Status: "active", TokenVersion: 1, PasswordHash: string(hash)}
	repo := &fakeAuthRepo{user: user}
	store := cache.NewMemoryStore()
	tokens := NewTokens("test-secret-with-at-least-thirty-two-bytes")
	svc := &Service{Tokens: tokens, store: store, authUsers: repo}

	raw, err := tokens.Sign(user)
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.Authenticate(ctx, raw)
	if err != nil || first == nil || first.ID != 7 || first.Status != "" {
		t.Fatalf("first authenticate: user=%+v err=%v", first, err)
	}
	if repo.lookups != 1 {
		t.Fatalf("cache miss should query DB once, lookups=%d", repo.lookups)
	}
	if _, ok, _ := store.Get(ctx, authCacheKey(7)); !ok {
		t.Fatal("auth cache should be populated after miss")
	}

	second, err := svc.Authenticate(ctx, raw)
	if err != nil || second == nil || second.ID != 7 {
		t.Fatalf("second authenticate: user=%+v err=%v", second, err)
	}
	if repo.lookups != 1 {
		t.Fatalf("auth cache hit should not query DB, lookups=%d", repo.lookups)
	}

	updated, err := svc.ChangePassword(ctx, *second, ChangePasswordInput{CurrentPassword: "OldPass123!", NewPassword: "NewPass456!"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.TokenVersion != 2 {
		t.Fatalf("expected token version bump, got %d", updated.TokenVersion)
	}
	if _, ok, _ := store.Get(ctx, authCacheKey(7)); ok {
		t.Fatal("auth cache should be deleted right after password change")
	}

	oldUser, err := svc.Authenticate(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	if oldUser != nil {
		t.Fatal("old token should be rejected immediately after password change")
	}

	newToken, err := tokens.Sign(updated)
	if err != nil {
		t.Fatal(err)
	}
	newUser, err := svc.Authenticate(ctx, newToken)
	if err != nil || newUser == nil || newUser.ID != 7 {
		t.Fatalf("new token authenticate: user=%+v err=%v", newUser, err)
	}

	// Cache now holds TokenVersion=2; presenting old token (tv=1) must be
	// rejected directly from cache without falling back to MySQL.
	lookupsBefore := repo.lookups
	staleUser, err := svc.Authenticate(ctx, raw)
	if err != nil || staleUser != nil {
		t.Fatalf("stale token should be rejected from cache: user=%+v err=%v", staleUser, err)
	}
	if repo.lookups != lookupsBefore {
		t.Fatalf("stale tokenVersion mismatch must not hit MySQL: before=%d after=%d", lookupsBefore, repo.lookups)
	}
}
