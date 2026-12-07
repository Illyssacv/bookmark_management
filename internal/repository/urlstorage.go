package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type URLStorage interface {
	StoreURL(ctx context.Context, key, url string, ttl time.Duration) (bool, error)
	GetURL(ctx context.Context, key string) (string, error)
}
type urlStorage struct {
	c *redis.Client
}

func NewURLStorage(c *redis.Client) URLStorage {
	return &urlStorage{c: c}
}
func (s *urlStorage) StoreURL(ctx context.Context, key, url string, ttl time.Duration) (bool, error) {
	return s.c.SetNX(ctx, "shorten:"+key, url, ttl).Result()
}
func (s *urlStorage) GetURL(ctx context.Context, key string) (string, error) {
	return s.c.Get(ctx, "shorten:"+key).Result()
}
