package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGenPassHandler_GeneratePassword(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name             string
		setupRequest     func(ctx gin.Context)
		setupMockService func(ctx context.Context)
		expectedStatus   int
		expectedResponse string
	}{{
		name: "sucess",
		setupRequest: func(ctx gin.Context) {
			ctx.Request = httptest.NewRequest(http.MethodGet, "/genpass", nil)
		},
		setupMockService: func(ctx context.Context) {

		},
	}}
}
