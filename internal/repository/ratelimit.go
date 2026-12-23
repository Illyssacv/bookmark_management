package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Runs in Redis so refill + take is atomic, and uses Redis TIME so all instances share one clock.
// Returns 0 when a token was taken, otherwise the seconds until the next token.
var takeTokenScript = redis.NewScript(`
local capacity, rate = tonumber(ARGV[1]), tonumber(ARGV[2])
local time = redis.call('TIME')
local now = tonumber(time[1]) + tonumber(time[2]) / 1000000
local bucket = redis.call('HMGET', KEYS[1], 'tokens', 'updated_at')
local tokens = tonumber(bucket[1] or capacity)
local updated_at = tonumber(bucket[2] or now)
tokens = math.min(capacity, tokens + math.max(0, now - updated_at) * rate)

local retry_after = 0
if tokens >= 1 then
	tokens = tokens - 1
else
	retry_after = math.ceil((1 - tokens) / rate)
end
redis.call('HSET', KEYS[1], 'tokens', tostring(tokens), 'updated_at', string.format('%.6f', now))
redis.call('EXPIRE', KEYS[1], math.ceil(capacity / rate))
return retry_after
`)

// RateLimiter is a token bucket per key.
type RateLimiter interface {
	// Take takes one token. It returns 0 if allowed, otherwise how long to wait for the next token.
	Take(ctx context.Context, key string) (time.Duration, error)
}

type rateLimiter struct {
	c        *redis.Client
	capacity int
	rate     float64
}

// NewRateLimiter allows bursts of capacity requests, refilled at rate tokens per second.
func NewRateLimiter(c *redis.Client, capacity int, rate float64) RateLimiter {
	return &rateLimiter{c: c, capacity: capacity, rate: rate}
}

func (l *rateLimiter) Take(ctx context.Context, key string) (time.Duration, error) {
	seconds, err := takeTokenScript.Run(ctx, l.c, []string{"ratelimit:" + key}, l.capacity, l.rate).Int64()
	return time.Duration(seconds) * time.Second, err
}
