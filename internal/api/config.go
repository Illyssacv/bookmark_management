package api

import (
	"github.com/google/uuid"
	"github.com/kelseyhightower/envconfig"
)

const envPrefix = "api"

type Config struct {
	AppPort     string `default:"8080" envconfig:"APP_PORT"`
	ServiceName string `default:"bookmark-management" envconfig:"SERVICE_NAME"`
	InstanceId  string `envconfig:"INSTANCE_ID"`
	LogLevel    string `default:"info" envconfig:"LOG_LEVEL"`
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
	if cfg.InstanceId == "" {
		cfg.InstanceId = uuid.NewString()
	}
	return &cfg, nil
}
