package handler

import (
	"awesomeProject1/internal/mocks/mockservice"
	"awesomeProject1/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthCheckHandler_HealthCheck(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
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
