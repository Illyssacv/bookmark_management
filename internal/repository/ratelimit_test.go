package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter_Take(t *testing.T) {
	t.Parallel()
	mr := miniredis.RunT(t)
	now := time.Unix(1_700_000_000, 0)
	mr.SetTime(now)
	// 2 tokens, one refilled every 2s
	limiter := NewRateLimiter(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 2, 0.5)

	steps := []struct {
		name     string
		at       time.Duration
		key      string
		expected time.Duration
	}{
		{"first of burst", 0, "a", 0},
		{"second of burst", 0, "a", 0},
		{"bucket empty", 0, "a", 2 * time.Second},
		{"other key has its own bucket", 0, "b", 0},
		{"half a token is not enough", time.Second, "a", time.Second},
		{"refilled one token", 2 * time.Second, "a", 0},
		{"empty again", 2 * time.Second, "a", 2 * time.Second},
		{"refill is capped: first", time.Hour, "a", 0},
		{"refill is capped: second", time.Hour, "a", 0},
		{"refill is capped: third", time.Hour, "a", 2 * time.Second},
	}
	for _, s := range steps {
		mr.SetTime(now.Add(s.at))
		got, err := limiter.Take(context.Background(), s.key)
		require.NoError(t, err, s.name)
		assert.Equal(t, s.expected, got, s.name)
	}
	assert.Equal(t, 4*time.Second, mr.TTL("ratelimit:a"))

	mr.Close()
	_, err := limiter.Take(context.Background(), "a")
	assert.Error(t, err)
}
