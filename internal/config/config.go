package config

import (
	"github.com/kelseyhightower/envconfig"
	"github.com/shopspring/decimal"
)

// Money is a decimal alias for flight pricing.
type Money = decimal.Decimal

// ServiceConfig holds service configuration loaded from environment variables
// with the SERVICE_ prefix.
type ServiceConfig struct {
	HTTPPort string `envconfig:"HTTP_PORT" default:"8080"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"info"`
}

// Load reads configuration from environment variables using prefix SERVICE.
func Load() (ServiceConfig, error) {
	var cfg ServiceConfig
	if err := envconfig.Process("service", &cfg); err != nil {
		return ServiceConfig{}, err
	}
	return cfg, nil
}
