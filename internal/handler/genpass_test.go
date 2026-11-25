package handler

import (
	"awesomeProject1/internal/mocks/mockservice"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

var testError = errors.New("test error")

func TestGenPassHandler_GeneratePassword(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name             string
		setupRequest     func(ctx *gin.Context)
		setupMockService func(ctx context.Context) *mockservice.GenPass
		expectedStatus   int
		expectedResponse string
	}{{
		name: "success",
		setupRequest: func(ctx *gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/genpass", nil)
		},
		setupMockService: func(ctx context.Context) *mockservice.GenPass {
			serviceMocks := mockservice.NewGenPass(t)
			serviceMocks.On("GeneratePassword", defaultPasswordLength).Return("123456789012", nil)
			return serviceMocks
		},
		expectedStatus:   http.StatusOK,
		expectedResponse: `{"password":"123456789012"}`,
	},
		{
			name: "service fail",
			setupRequest: func(ctx *gin.Context) {
				ctx.Request = httptest.NewRequest(http.MethodGet, "/genpass", nil)
			},
			setupMockService: func(ctx context.Context) *mockservice.GenPass {
				serviceMocks := mockservice.NewGenPass(t)
				serviceMocks.On("GeneratePassword", defaultPasswordLength).Return("", testError)
				return serviceMocks
			},
			expectedStatus:   http.StatusInternalServerError,
			expectedResponse: `{"error":"Internal Server Error!"}`,
		}}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rc := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rc)
			tc.setupRequest(ctx)
			mockSvc := tc.setupMockService(ctx)

			testHandler := NewGenPass(mockSvc)
			testHandler.GeneratePassword(ctx)

			assert.Equal(t, tc.expectedStatus, rc.Code)
			assert.Equal(t, tc.expectedResponse, rc.Body.String())
		})
	}
}
