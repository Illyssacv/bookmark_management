package repository

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrURLNotFound = errors.New("url not found")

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
	url, err := s.c.Get(ctx, "shorten:"+key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrURLNotFound
	}
	return url, err
}
