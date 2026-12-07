package handler

import (
	"awesomeProject1/internal/mocks/mockservice"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestShortenURL(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name             string
		body             string
		setupMockService func(svc *mockservice.ShortenURLService)
		expectedCode     int
		expectedBody     string
	}{
		{
			name: "success with default ttl",
			body: `{"url":"https://google.com"}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {
				svc.EXPECT().CreateShortenLink(mock.Anything, "https://google.com", 604800*time.Second).Return("abc1234", nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: `{"short_url":"abc1234"}`,
		},
		{
			name: "success with custom ttl",
			body: `{"url":"https://google.com","ttl":60}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {
				svc.EXPECT().CreateShortenLink(mock.Anything, "https://google.com", time.Minute).Return("abc1234", nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: `{"short_url":"abc1234"}`,
		},
		{
			name:             "invalid json",
			body:             `{`,
			setupMockService: func(svc *mockservice.ShortenURLService) {},
			expectedCode:     http.StatusBadRequest,
		},
		{
			name:             "missing url",
			body:             `{}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {},
			expectedCode:     http.StatusBadRequest,
		},
		{
			name:             "invalid url",
			body:             `{"url":"not-a-url"}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {},
			expectedCode:     http.StatusBadRequest,
		},
		{
			name:             "ttl zero",
			body:             `{"url":"https://google.com","ttl":0}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {},
			expectedCode:     http.StatusBadRequest,
		},
		{
			name: "service error",
			body: `{"url":"https://google.com"}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {
				svc.EXPECT().CreateShortenLink(mock.Anything, "https://google.com", 604800*time.Second).Return("", assert.AnError)
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"error":"Internal Server Error"}`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rc := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rc)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/links/shorten", strings.NewReader(tc.body))

			svc := mockservice.NewShortenURLService(t)
			tc.setupMockService(svc)
			NewShortenURLHandler(svc).ShortenURL(ctx)

			assert.Equal(t, tc.expectedCode, rc.Code)
			if tc.expectedBody != "" {
				assert.JSONEq(t, tc.expectedBody, rc.Body.String())
			}
		})
	}
}
