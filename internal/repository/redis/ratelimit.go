package redisrepo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"go-backend/internal/domain"

	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	rdb *redis.Client
}

func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{rdb: rdb}
}

type RateLimitResult struct {
	Allowed   bool
	Limit     int64
	Remaining int64
	ResetAt   time.Time
}

var fixedWindowLua = redis.NewScript(`
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local now_ms = tonumber(ARGV[3])

local cur = redis.call("INCR", key)
if cur == 1 then
  redis.call("PEXPIRE", key, window_ms)
end

local ttl = redis.call("PTTL", key)
if ttl < 0 then
  ttl = window_ms
  redis.call("PEXPIRE", key, window_ms)
end

local allowed = 1
if cur > limit then
  allowed = 0
end

local remaining = limit - cur
if remaining < 0 then remaining = 0 end

local reset_at_ms = now_ms + ttl
return {allowed, cur, remaining, ttl, reset_at_ms}
`)

func (l *RateLimiter) AllowIP(ctx context.Context, ip string, limit int64, window time.Duration, now time.Time) (RateLimitResult, error) {
	if l == nil || l.rdb == nil {
		return RateLimitResult{}, redis.ErrClosed
	}
	if limit <= 0 {
		return RateLimitResult{}, domain.ErrInvalidArgument
	}
	if window <= 0 {
		return RateLimitResult{}, domain.ErrInvalidArgument
	}

	h := sha256.Sum256([]byte(ip))
	key := "rl:ip:" + hex.EncodeToString(h[:])

	windowMS := window.Milliseconds()
	if windowMS <= 0 {
		windowMS = 1
	}

	res, err := fixedWindowLua.Run(ctx, l.rdb, []string{key}, strconv.FormatInt(limit, 10), strconv.FormatInt(windowMS, 10), strconv.FormatInt(now.UnixMilli(), 10)).Result()
	if err != nil {
		return RateLimitResult{}, err
	}

	arr, ok := res.([]any)
	if !ok || len(arr) != 5 {
		return RateLimitResult{}, errors.New("unexpected redis response")
	}

	allowed := toInt64(arr[0]) == 1
	remaining := toInt64(arr[2])
	resetAt := time.UnixMilli(toInt64(arr[4]))

	return RateLimitResult{
		Allowed:   allowed,
		Limit:     limit,
		Remaining: remaining,
		ResetAt:   resetAt,
	}, nil
}

func toInt64(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(t, 10, 64)
		return n
	case []byte:
		n, _ := strconv.ParseInt(string(t), 10, 64)
		return n
	default:
		return 0
	}
}

