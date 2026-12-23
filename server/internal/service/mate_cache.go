package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"campus-fellow/server/internal/model"
)

const (
	matesVersionKey    = "mates:ver"
	matesCacheTTL      = 45 * time.Second
	matesEmptyCacheTTL = 10 * time.Second
)

// cachedMates implements Cache-Aside for the public mate square listing. The
// viewer id is part of the key because the payload contains per-viewer fields
// (application status, favorites, protected contact). "mine" and personalized
// recommendations bypass the cache entirely. Any cache error logs a warning
// and falls through to MySQL so the main flow never fails because of Redis.
func (s *Service) cachedMates(ctx context.Context, user model.User, f model.Filter) (model.Page[model.Mate], error) {
	if s.store == nil || f.Mine || f.Recommended {
		return s.queryMates(ctx, user, f)
	}
	version, ok, err := s.store.Get(ctx, matesVersionKey)
	if err != nil {
		slog.Warn("mate cache version read failed; falling back to MySQL", "error", err)
		return s.queryMates(ctx, user, f)
	}
	if !ok {
		version = "0"
	}
	key := mateListCacheKey(version, user.ID, f)
	if raw, hit, err := s.store.Get(ctx, key); err != nil {
		slog.Warn("mate cache read failed; falling back to MySQL", "key", key, "error", err)
	} else if hit {
		var page model.Page[model.Mate]
		if err := json.Unmarshal([]byte(raw), &page); err == nil {
			return page, nil
		}
		slog.Warn("mate cache payload decode failed; falling back to MySQL", "key", key)
	}
	page, err := s.queryMates(ctx, user, f)
	if err != nil {
		return page, err
	}
	if payload, err := json.Marshal(page); err == nil {
		ttl := matesCacheTTL
		if len(page.Items) == 0 {
			// Short TTL for empty results to prevent cache penetration.
			ttl = matesEmptyCacheTTL
		}
		if err := s.store.Set(ctx, key, string(payload), ttl); err != nil {
			slog.Warn("mate cache write failed", "key", key, "error", err)
		}
	}
	return page, nil
}

func (s *Service) queryMates(ctx context.Context, user model.User, f model.Filter) (model.Page[model.Mate], error) {
	page, err := s.matesSource().Mates(ctx, user.ID, f)
	if err != nil {
		return page, err
	}
	for i := range page.Items {
		protectContact(&page.Items[i], user)
	}
	return page, nil
}

func (s *Service) invalidateMatesCache(ctx context.Context) {
	if s.store == nil {
		return
	}
	if _, err := s.store.Incr(ctx, matesVersionKey); err != nil {
		slog.Warn("mate cache invalidation failed", "error", err)
	}
}

func mateListCacheKey(version string, viewer int64, f model.Filter) string {
	tags := append([]string(nil), f.Tags...)
	sort.Strings(tags)
	canonical := fmt.Sprintf("v=%s|u=%d|q=%s|media=%s|campus=%s|open=%t|tr=%s|er=%s|ed=%s|aid=%d|p=%d|ps=%d|tags=%s",
		version, viewer, f.Query, f.Media, f.Campus, f.OpenOnly, f.TimeRange, f.EventRange, f.EventDate,
		f.AuthorID, f.Page, f.PageSize, strings.Join(tags, "\x1f"))
	sum := sha256.Sum256([]byte(canonical))
	return "mates:list:" + hex.EncodeToString(sum[:])
}
