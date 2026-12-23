package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRateLimit(t *testing.T) {
	t.Setenv("RATE_LIMIT_CAPACITY", "2")
	t.Setenv("RATE_LIMIT_PER_SECOND", "0.01")
	router, _ := newShortenTestEngine(t)

	call := func(path, remoteAddr, forwardedFor string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = remoteAddr
		req.Header.Set("X-Forwarded-For", forwardedFor)
		rc := httptest.NewRecorder()
		router.ServeHTTP(rc, req)
		return rc
	}
	const path = "/v1/links/redirect/abc1234"

	assert.Equal(t, http.StatusNotFound, call(path, "10.0.0.1:1000", "1.1.1.1").Code)
	assert.Equal(t, http.StatusNotFound, call(path, "10.0.0.1:1001", "2.2.2.2").Code)

	// a spoofed X-Forwarded-For must not give a fresh bucket
	limited := call(path, "10.0.0.1:1002", "3.3.3.3")
	assert.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.NotEmpty(t, limited.Header().Get("Retry-After"))

	assert.Equal(t, http.StatusNotFound, call(path, "10.0.0.2:1000", "").Code, "other IP")
	assert.Equal(t, http.StatusOK, call("/health-check", "10.0.0.1:1003", "").Code, "health check is not limited")
}

func TestRateLimit_TrustedProxy(t *testing.T) {
	t.Setenv("RATE_LIMIT_CAPACITY", "1")
	t.Setenv("RATE_LIMIT_PER_SECOND", "0.01")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.1")
	router, _ := newShortenTestEngine(t)

	for _, clientIP := range []string{"1.1.1.1", "2.2.2.2"} {
		req := httptest.NewRequest(http.MethodGet, "/v1/links/redirect/abc1234", nil)
		req.RemoteAddr = "10.0.0.1:1000"
		req.Header.Set("X-Forwarded-For", clientIP)
		rc := httptest.NewRecorder()
		router.ServeHTTP(rc, req)
		assert.Equal(t, http.StatusNotFound, rc.Code, clientIP)
	}
}
