package api

import (
	"errors"

	"github.com/google/uuid"
	"github.com/kelseyhightower/envconfig"
)

const envPrefix = "api"

type Config struct {
	AppPort     string `default:"8080" envconfig:"APP_PORT"`
	ServiceName string `default:"bookmark-management" envconfig:"SERVICE_NAME"`
	InstanceId  string `envconfig:"INSTANCE_ID"`
	LogLevel    string `default:"info" envconfig:"LOG_LEVEL"`
	// Token bucket per client IP on /v1/links: burst size and refill speed.
	RateLimitCapacity  int     `default:"20" envconfig:"RATE_LIMIT_CAPACITY"`
	RateLimitPerSecond float64 `default:"5" envconfig:"RATE_LIMIT_PER_SECOND"`
	// IPs/CIDRs of reverse proxies whose X-Forwarded-For is believed; empty trusts none.
	TrustedProxies []string `envconfig:"TRUSTED_PROXIES"`
}

//	func NewConfig() (*Config, error) {
//		cfg := &Config{}
//		if err := envconfig.Process("api", cfg); err != nil {
//			return nil, err
//		}
//		return cfg, nil
//	}
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("api", &cfg); err != nil {
		return nil, err
	}
	if cfg.RateLimitCapacity < 1 || !(cfg.RateLimitPerSecond > 0) {
		return nil, errors.New("RATE_LIMIT_CAPACITY must be >= 1 and RATE_LIMIT_PER_SECOND must be > 0")
	}
	if cfg.InstanceId == "" {
		cfg.InstanceId = uuid.NewString()
	}
	return &cfg, nil
}
