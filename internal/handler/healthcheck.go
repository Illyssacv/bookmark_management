package handler

import (
	"awesomeProject1/internal/service"

	"github.com/gin-gonic/gin"
)

type HealthCheckHandler interface {
	HealthCheck(ctx *gin.Context)
}
type healthCheckHandler struct {
	heathCheckSvc service.HealthCheckService
}

func NewHeathCheckHandler(hcSvc service.HealthCheckService) HealthCheckHandler {
	return &healthCheckHandler{
		heathCheckSvc: hcSvc,
	}
}
func (h *healthCheckHandler) HealthCheck(ctx *gin.Context) {

	ctx.JSON(200, gin.H{
		"message":      "OK",
		"service-name": h.heathCheckSvc.Check().ServiceName,
		"instance-id":  h.heathCheckSvc.Check().InstanceID,
	})
}
