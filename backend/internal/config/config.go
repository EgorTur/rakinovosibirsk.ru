// Package config loads runtime configuration from environment variables.
package config

import (
	"errors"
	"os"
)

// Config contains all settings required by the web service.
type Config struct {
	AppEnv      string
	HTTPAddr    string
	DatabaseURL string
	Version     string
}

// Load reads configuration from the process environment.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:      getenv("APP_ENV", "development"),
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Version:     getenv("APP_VERSION", "dev"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
