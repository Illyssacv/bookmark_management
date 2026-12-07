package handler

import (
	"awesomeProject1/internal/mocks/mockservice"
	"awesomeProject1/internal/service"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// SetMode writes a gin global: set it once here, not inside parallel tests (data race).
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func TestHealthCheckHandler_HealthCheck(t *testing.T) {
	t.Parallel()
	svc := mockservice.NewHealthCheckService(t)
	svc.EXPECT().Check().Return(service.HealthStatus{
		InstanceID:  "TEST_INSTANCE_ID",
		ServiceName: "BOOKMARK_SERVICE",
	})
	h := NewHeathCheckHandler(svc)
	rc := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rc)
	ctx.Request = httptest.NewRequest("GET", "/health-check", nil)

	h.HealthCheck(ctx)
	assert.Equal(t, http.StatusOK, rc.Code)
	assert.JSONEq(t, `{"message":"OK","instance-id":"TEST_INSTANCE_ID","service-name":"BOOKMARK_SERVICE"}`, rc.Body.String())
}
