package service

type HealthStatus struct {
	InstanceID  string
	ServiceName string
}

//go:generate mockery --name HealthCheckService  --filename healthcheck_mock.go --outpkg mocks
type HealthCheckService interface {
	Check() HealthStatus
}
type healthCheckService struct {
	status HealthStatus
}

func NewHealthCheckService(status HealthStatus) HealthCheckService {
	return &healthCheckService{
		status,
	}
}
func (s *healthCheckService) Check() HealthStatus {
	return s.status
}
