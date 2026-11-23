package integration_test

import (
	"awesomeProject1/internal/api"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testError = errors.New("test error")

func TestGenPassEndpoint(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string

		setupTestHTTP func(api api.Engine) *httptest.ResponseRecorder

		expectedStatusCode   int
		expectedResponseBody string
	}{{
		name: "normal case ",
		setupTestHTTP: func(api api.Engine) *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", "/genpass", nil)
			rc := httptest.NewRecorder()
			api.ServeHTTP(rc, req)
			return rc
		},
		expectedStatusCode:   http.StatusOK,
		expectedResponseBody: `{"password":`,
	}, {
		name: "wrong ep",
		setupTestHTTP: func(api api.Engine) *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", "/wrong", nil)
			rc := httptest.NewRecorder()
			api.ServeHTTP(rc, req)
			return rc
		},
		expectedStatusCode:   http.StatusNotFound,
		expectedResponseBody: "404 page not found",
	},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			testAPI := api.NewEngine(&api.Config{})
			rc := tc.setupTestHTTP(testAPI)
			assert.Equal(t, tc.expectedStatusCode, rc.Code)
			assert.Contains(t, rc.Body.String(), tc.expectedResponseBody)
		})
	}
}
