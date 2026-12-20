package config

import (
	"fmt"
	"os"
	"time"
)

const (
	MiddlewareVersion        = "0.1.0"
	DefaultFintrafficBaseURL = "https://rata.digitraffic.fi/api/v1"
)

type Config struct {
	// HTTP Client Configuration
	HTTPTimeout time.Duration
	// Fintraffic API Configuration
	FintrafficBaseURL   string
	FintrafficUserAgent string
}

func getEnvString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvTimeDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return fallback
		}
		return parsed
	}
	return fallback
}

// Load returns the environment configuration for rails
func Load() (*Config, error) {
	return &Config{
		HTTPTimeout:         getEnvTimeDuration("HTTP_TIMEOUT", 30*time.Second),
		FintrafficBaseURL:   getEnvString("FINTRAFFIC_BASE_URL", DefaultFintrafficBaseURL),
		FintrafficUserAgent: getEnvString("FINTRAFFIC_USER_AGENT", fmt.Sprintf("rails-middleware/%s", MiddlewareVersion)),
	}, nil
}

// Version returns the current middleware version (e.g. "0.1.0") as a string
func (c *Config) Version() string {
	return MiddlewareVersion
}
