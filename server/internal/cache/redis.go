package cache

import (
	"context"
	"errors"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClient implements both Store and RateLimiter on top of go-redis/v9.
// Short dial/read/write timeouts keep the fallback path fast when Redis is
// unreachable, so callers can log a warning and degrade to MySQL instead of
// blocking requests.
type RedisClient struct {
	client *redis.Client
	seq    atomic.Uint64
}

func NewRedis(addr, password string, db int) *RedisClient {
	return &RedisClient{client: redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
		MaxRetries:   1,
	})}
}

func (r *RedisClient) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }
func (r *RedisClient) Close() error                   { return r.client.Close() }

func (r *RedisClient) Get(ctx context.Context, key string) (string, bool, error) {
	value, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func (r *RedisClient) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	return r.client.Set(ctx, key, val, ttl).Err()
}

func (r *RedisClient) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}

func (r *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

// slidingWindowScript atomically trims expired entries, rejects requests over
// the limit with a retry delay, and otherwise records the current request.
// ARGV: now (ms), window (ms), limit, unique member. Returns {allowed, retrySeconds}.
var slidingWindowScript = redis.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]
redis.call('ZREMRANGEBYSCORE', key, '-inf', now - window)
local count = redis.call('ZCARD', key)
if count >= limit then
  local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
  local retry = window
  if oldest[2] then
    retry = tonumber(oldest[2]) + window - now
  end
  if retry < 1 then
    retry = 1
  end
  return {0, math.ceil(retry / 1000)}
end
redis.call('ZADD', key, now, member)
redis.call('PEXPIRE', key, window)
return {1, 0}
`)

func (r *RedisClient) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int, error) {
	if limit <= 0 || window <= 0 {
		return true, 0, nil
	}
	nowMs := time.Now().UnixMilli()
	member := strconv.FormatInt(nowMs, 10) + "-" + strconv.FormatUint(r.seq.Add(1), 10)
	raw, err := slidingWindowScript.Run(ctx, r.client, []string{key}, nowMs, window.Milliseconds(), limit, member).Slice()
	if err != nil {
		return false, 0, err
	}
	if len(raw) != 2 {
		return false, 0, errors.New("unexpected rate limiter script response")
	}
	allowed, _ := raw[0].(int64)
	if allowed == 1 {
		return true, 0, nil
	}
	retry, _ := raw[1].(int64)
	if retry < 1 {
		retry = 1
	}
	return false, int(retry), nil
}
