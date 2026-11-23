package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Đơn giản nên không cần follow theo table driven
func TestHealthCheckService_Check(t *testing.T) {
	expected := HealthStatus{
		InstanceID:  "test-instance",
		ServiceName: "test-service",
	}

	service := NewHealthCheckService(expected)
	assert.Equal(t, expected, service.Check())
}
