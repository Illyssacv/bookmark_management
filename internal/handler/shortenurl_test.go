package handler

import (
	"awesomeProject1/internal/mocks/mockservice"
	"awesomeProject1/internal/service"
	"context"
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
			name:             "javascript url",
			body:             `{"url":"javascript:alert(1)"}`,
			setupMockService: func(svc *mockservice.ShortenURLService) {},
			expectedCode:     http.StatusBadRequest,
		},
		{
			name:             "ftp url",
			body:             `{"url":"ftp://example.com/file"}`,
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
			name:             "ttl over one year",
			body:             `{"url":"https://google.com","ttl":31536001}`,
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
func TestShortenURLHandler_Redirect(t *testing.T) {
	t.Parallel()
	testCase := []struct {
		name             string
		setupMockService func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService
		setupTestRequest func(ctx *gin.Context)

		expectedCode int
		expectedURL  string
	}{{
		name: "success",
		setupMockService: func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService {

			mockSvc := mockservice.NewShortenURLService(t)
			mockSvc.On("GetURLFromCode", ctx, "abc1234").Return("https://google.com", nil)
			return mockSvc
		},
		setupTestRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/links/redirect/abc1234", nil)
			ctx.Params = gin.Params{{Key: "code", Value: "abc1234"}}
		},
		expectedCode: http.StatusFound,
		expectedURL:  "https://google.com",
	}, {
		name: "code not found",
		setupMockService: func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService {
			mockSvc := mockservice.NewShortenURLService(t)
			mockSvc.On("GetURLFromCode", ctx, "abc1234").Return("", service.ErrCodeNotFound)
			return mockSvc
		},
		setupTestRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/links/redirect/abc1234", nil)
			ctx.Params = gin.Params{{Key: "code", Value: "abc1234"}}
		},
		expectedCode: http.StatusNotFound,
	}, {
		name: "service error",
		setupMockService: func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService {
			mockSvc := mockservice.NewShortenURLService(t)
			mockSvc.On("GetURLFromCode", ctx, "abc1234").Return("", assert.AnError)
			return mockSvc
		},
		setupTestRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/links/redirect/abc1234", nil)
			ctx.Params = gin.Params{{Key: "code", Value: "abc1234"}}
		},
		expectedCode: http.StatusInternalServerError,
	}, {
		name: "empty code",
		setupMockService: func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService {
			return mockservice.NewShortenURLService(t)
		},
		setupTestRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/links/redirect/", nil)
		},
		expectedCode: http.StatusBadRequest,
	}, {
		name: "code too short",
		setupMockService: func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService {
			return mockservice.NewShortenURLService(t)
		},
		setupTestRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/links/redirect/abc", nil)
			ctx.Params = gin.Params{{Key: "code", Value: "abc"}}
		},
		expectedCode: http.StatusBadRequest,
	}, {
		name: "code with special character",
		setupMockService: func(ctx context.Context, t *testing.T) *mockservice.ShortenURLService {
			return mockservice.NewShortenURLService(t)
		},
		setupTestRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/links/redirect/abc-123", nil)
			ctx.Params = gin.Params{{Key: "code", Value: "abc-123"}}
		},
		expectedCode: http.StatusBadRequest,
	},
	}
	for _, tc := range testCase {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			//
			rc := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rc)
			tc.setupTestRequest(ctx)

			svc := tc.setupMockService(ctx.Request.Context(), t)
			NewShortenURLHandler(svc).Redirect(ctx)

			assert.Equal(t, tc.expectedCode, rc.Code)
			if tc.expectedURL != "" {
				assert.Equal(t, tc.expectedURL, rc.Header().Get("Location"))
			}
		})
	}
}
