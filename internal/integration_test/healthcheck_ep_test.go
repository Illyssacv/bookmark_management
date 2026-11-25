package integration

import (
	"awesomeProject1/internal/api"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type healthCheckResponse struct {
	Message     string `json:"message"`
	ServiceName string `json:"service-name"`
	InstanceID  string `json:"instance-id"`
}

func callHealthCheck(t *testing.T, router http.Handler) healthCheckResponse {
	t.Helper()
	rc := httptest.NewRecorder()
	router.ServeHTTP(rc, httptest.NewRequest(http.MethodGet, "/health-check", nil))
	require.Equal(t, http.StatusOK, rc.Code)
	var response healthCheckResponse
	require.NoError(t, json.Unmarshal(rc.Body.Bytes(), &response))
	return response
}
func newTestEngine(t *testing.T, instanceID string, serviceName string) api.Engine {
	t.Helper()
	t.Setenv("SERVICE_NAME", serviceName)
	t.Setenv("INSTANCE_ID", instanceID)
	cfg, err := api.Load()
	require.NoError(t, err)

	router := api.NewEngine(cfg)

	return router

}
func TestHealthCheck_WithoutInstanceIDFromEnv(t *testing.T) {
	instanceID := ""
	serviceName := "BOOKMARK_SERVICE_TEST"
	router := newTestEngine(t, instanceID, serviceName)
	first := callHealthCheck(t, router)
	second := callHealthCheck(t, router)

	assert.Equal(t, "OK", first.Message)
	assert.Equal(t, serviceName, first.ServiceName)

	parsed, err := uuid.Parse(first.InstanceID)
	require.NoError(t, err)
	assert.Equal(t, uuid.Version(4), parsed.Version())

	assert.Equal(t, first.InstanceID, second.InstanceID)

}
func TestHealthCheck_UseInstanceIDFromEnv(t *testing.T) {
	instanceID := "TEST_INSTANCE_ID"
	serviceName := "BOOKMARK_SERVICE_TEST"
	router := newTestEngine(t, instanceID, serviceName)
	first := callHealthCheck(t, router)

	assert.Equal(t, "OK", first.Message)
	assert.Equal(t, serviceName, first.ServiceName)
	assert.Equal(t, instanceID, first.InstanceID)
}
