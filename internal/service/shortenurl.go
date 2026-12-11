package service

import (
	"awesomeProject1/internal/repository"
	"context"
	"errors"
	"time"
)

const (
	defaultCodeLength = 7
	maxCodeRetry      = 5
)

var (
	ErrCodeExhausted = errors.New("could not generate a unique code")
	// ErrCodeNotFound re-exports the repository error so handlers depend only on service.
	ErrCodeNotFound = repository.ErrURLNotFound
)

type ShortenURLService interface {
	CreateShortenLink(ctx context.Context, url string, ttl time.Duration) (string, error)
	GetURLFromCode(ctx context.Context, code string) (string, error)
}
type shortenURLService struct {
	repo    repository.URLStorage
	codeGen GenPass
}

func NewShortenURLService(r repository.URLStorage, codeGen GenPass) ShortenURLService {
	return &shortenURLService{
		repo:    r,
		codeGen: codeGen,
	}
}

// CreateShortenLink
func (s *shortenURLService) CreateShortenLink(ctx context.Context, url string, ttl time.Duration) (string, error) {

	for i := 0; i < maxCodeRetry; i++ {

		//generate code
		code, err := s.codeGen.GeneratePassword(defaultCodeLength)
		if err != nil {
			return "", err
		}
		// Tríes to store URL with generated code
		ok, err := s.repo.StoreURL(ctx, code, url, ttl)
		if err != nil {
			return "", err
		}
		if ok {
			return code, nil
		}
	}
	// all retries failed
	return "", ErrCodeExhausted
}
func (s *shortenURLService) GetURLFromCode(ctx context.Context, code string) (string, error) {
	return s.repo.GetURL(ctx, code)
}
