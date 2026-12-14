// External test package: mockservice imports service, so package service would cycle.
package service_test

import (
	"awesomeProject1/internal/mocks/mockrepository"
	"awesomeProject1/internal/mocks/mockservice"
	"awesomeProject1/internal/service"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestShortenURLService_CreateShortenLink(t *testing.T) {
	t.Parallel()
	const (
		url = "https://google.com"
		ttl = time.Hour
	)
	ctx := context.Background()

	testCases := []struct {
		name         string
		setupMocks   func(gen *mockservice.GenPass, repo *mockrepository.URLStorage)
		expectedCode string
		expectedErr  error
	}{
		{
			name: "success on first try",
			setupMocks: func(gen *mockservice.GenPass, repo *mockrepository.URLStorage) {
				gen.EXPECT().GeneratePassword(7).Return("abc1234", nil).Once()
				repo.EXPECT().StoreURL(ctx, "abc1234", url, ttl).Return(true, nil).Once()
			},
			expectedCode: "abc1234",
		},
		{
			name: "code collision then success",
			setupMocks: func(gen *mockservice.GenPass, repo *mockrepository.URLStorage) {
				gen.EXPECT().GeneratePassword(7).Return("dup1234", nil).Once()
				gen.EXPECT().GeneratePassword(7).Return("new1234", nil).Once()
				repo.EXPECT().StoreURL(ctx, "dup1234", url, ttl).Return(false, nil).Once()
				repo.EXPECT().StoreURL(ctx, "new1234", url, ttl).Return(true, nil).Once()
			},
			expectedCode: "new1234",
		},
		{
			name: "all retries collide",
			setupMocks: func(gen *mockservice.GenPass, repo *mockrepository.URLStorage) {
				gen.EXPECT().GeneratePassword(7).Return("dup1234", nil).Times(5)
				repo.EXPECT().StoreURL(ctx, "dup1234", url, ttl).Return(false, nil).Times(5)
			},
			expectedErr: service.ErrCodeExhausted,
		},
		{
			name: "generate code error",
			setupMocks: func(gen *mockservice.GenPass, repo *mockrepository.URLStorage) {
				gen.EXPECT().GeneratePassword(7).Return("", assert.AnError).Once()
			},
			expectedErr: assert.AnError,
		},
		{
			name: "repository error",
			setupMocks: func(gen *mockservice.GenPass, repo *mockrepository.URLStorage) {
				gen.EXPECT().GeneratePassword(7).Return("abc1234", nil).Once()
				repo.EXPECT().StoreURL(ctx, "abc1234", url, ttl).Return(false, assert.AnError).Once()
			},
			expectedErr: assert.AnError,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gen := mockservice.NewGenPass(t)
			repo := mockrepository.NewURLStorage(t)
			tc.setupMocks(gen, repo)

			code, err := service.NewShortenURLService(repo, gen).CreateShortenLink(ctx, url, ttl)

			assert.ErrorIs(t, err, tc.expectedErr)
			assert.Equal(t, tc.expectedCode, code)
		})
	}
}
