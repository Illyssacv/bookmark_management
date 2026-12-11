package integration

import (
	"awesomeProject1/internal/api"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newShortenTestEngine(t *testing.T) (api.Engine, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	t.Setenv("REDIS_ADDRESS", mr.Addr())
	cfg, err := api.Load()
	require.NoError(t, err)
	return api.NewEngine(cfg), mr
}

func callShorten(router http.Handler, body string) *httptest.ResponseRecorder {
	rc := httptest.NewRecorder()
	router.ServeHTTP(rc, httptest.NewRequest(http.MethodPost, "/v1/links/shorten", strings.NewReader(body)))
	return rc
}

func TestShortenURLEndpoint_Success(t *testing.T) {
	router, mr := newShortenTestEngine(t)

	rc := callShorten(router, `{"url":"https://google.com","ttl":60}`)

	require.Equal(t, http.StatusOK, rc.Code)
	var resp struct {
		ShortURL string `json:"short_url"`
	}
	require.NoError(t, json.Unmarshal(rc.Body.Bytes(), &resp))
	assert.Regexp(t, `^[a-zA-Z0-9]{7}$`, resp.ShortURL)

	stored, err := mr.Get("shorten:" + resp.ShortURL)
	require.NoError(t, err)
	assert.Equal(t, "https://google.com", stored)
	assert.Equal(t, time.Minute, mr.TTL("shorten:"+resp.ShortURL))
}

func TestShortenURLEndpoint_BadRequest(t *testing.T) {
	router, _ := newShortenTestEngine(t)

	rc := callShorten(router, `{"url":"not-a-url"}`)

	assert.Equal(t, http.StatusBadRequest, rc.Code)
}

func callRedirect(router http.Handler, code string) *httptest.ResponseRecorder {
	rc := httptest.NewRecorder()
	router.ServeHTTP(rc, httptest.NewRequest(http.MethodGet, "/v1/links/redirect/"+code, nil))
	return rc
}

func TestShortenThenRedirect(t *testing.T) {
	router, _ := newShortenTestEngine(t)

	rc := callShorten(router, `{"url":"https://google.com"}`)
	require.Equal(t, http.StatusOK, rc.Code)
	var resp struct {
		ShortURL string `json:"short_url"`
	}
	require.NoError(t, json.Unmarshal(rc.Body.Bytes(), &resp))

	rc = callRedirect(router, resp.ShortURL)

	assert.Equal(t, http.StatusMovedPermanently, rc.Code)
	assert.Equal(t, "https://google.com", rc.Header().Get("Location"))
}

func TestRedirectEndpoint(t *testing.T) {
	testCases := []struct {
		name             string
		setup            func(mr *miniredis.Miniredis)
		expectedStatus   int
		expectedLocation string
	}{
		{
			name: "found",
			setup: func(mr *miniredis.Miniredis) {
				require.NoError(t, mr.Set("shorten:abc1234", "https://google.com"))
			},
			expectedStatus:   http.StatusMovedPermanently,
			expectedLocation: "https://google.com",
		},
		{
			name:           "not found",
			setup:          func(mr *miniredis.Miniredis) {},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "expired",
			setup: func(mr *miniredis.Miniredis) {
				require.NoError(t, mr.Set("shorten:abc1234", "https://google.com"))
				mr.SetTTL("shorten:abc1234", time.Minute)
				mr.FastForward(time.Minute)
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "redis down",
			setup:          func(mr *miniredis.Miniredis) { mr.Close() },
			expectedStatus: http.StatusInternalServerError,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			router, mr := newShortenTestEngine(t)
			tc.setup(mr)

			rc := callRedirect(router, "abc1234")

			assert.Equal(t, tc.expectedStatus, rc.Code)
			assert.Equal(t, tc.expectedLocation, rc.Header().Get("Location"))
		})
	}
}

func TestShortenURLEndpoint_RedisDown(t *testing.T) {
	router, mr := newShortenTestEngine(t)
	mr.Close()

	rc := callShorten(router, `{"url":"https://google.com"}`)

	assert.Equal(t, http.StatusInternalServerError, rc.Code)
}
