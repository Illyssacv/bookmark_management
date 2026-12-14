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

func newTestStorage(t *testing.T) (URLStorage, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	return NewURLStorage(redis.NewClient(&redis.Options{Addr: mr.Addr()})), mr
}

func TestURLStorage_StoreURL(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		setup      func(mr *miniredis.Miniredis)
		expectedOK bool
		expectErr  bool
	}{
		{
			name:       "store new key",
			setup:      func(mr *miniredis.Miniredis) {},
			expectedOK: true,
		},
		{
			name: "key already exists",
			setup: func(mr *miniredis.Miniredis) {
				require.NoError(t, mr.Set("shorten:abc1234", "https://old.com"))
			},
			expectedOK: false,
		},
		{
			name:      "redis down",
			setup:     func(mr *miniredis.Miniredis) { mr.Close() },
			expectErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo, mr := newTestStorage(t)
			tc.setup(mr)

			ok, err := repo.StoreURL(context.Background(), "abc1234", "https://google.com", time.Hour)

			if tc.expectErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expectedOK, ok)
			if ok {
				assert.Equal(t, time.Hour, mr.TTL("shorten:abc1234"))
			}
		})
	}
}

func TestURLStorage_GetURL(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		setup       func(mr *miniredis.Miniredis)
		expectedURL string
		expectedErr error
	}{
		{
			name: "found",
			setup: func(mr *miniredis.Miniredis) {
				require.NoError(t, mr.Set("shorten:abc1234", "https://google.com"))
			},
			expectedURL: "https://google.com",
		},
		{
			name:        "not found",
			setup:       func(mr *miniredis.Miniredis) {},
			expectedErr: ErrURLNotFound,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo, mr := newTestStorage(t)
			tc.setup(mr)

			url, err := repo.GetURL(context.Background(), "abc1234")

			assert.ErrorIs(t, err, tc.expectedErr)
			assert.Equal(t, tc.expectedURL, url)
		})
	}
}

func TestURLStorage_Expire(t *testing.T) {
	t.Parallel()
	repo, mr := newTestStorage(t)
	ctx := context.Background()

	_, err := repo.StoreURL(ctx, "abc1234", "https://google.com", time.Minute)
	require.NoError(t, err)
	mr.FastForward(time.Minute)

	_, err = repo.GetURL(ctx, "abc1234")
	assert.ErrorIs(t, err, ErrURLNotFound)
}
