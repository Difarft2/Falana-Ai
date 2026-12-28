package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
)

// Config contains runtime configuration loaded from environment variables.
// Secrets are never hard-coded and are supplied through the environment.
type Config struct {
	Environment string
	HTTPAddr    string
	LogLevel    slog.Level
	DatabaseURL string
}

// Load reads FALA core configuration from the process environment.
func Load() (Config, error) {
	cfg := Config{
		Environment: strings.TrimSpace(getEnv("FALA_ENV", "local")),
		HTTPAddr:    strings.TrimSpace(getEnv("FALA_HTTP_ADDR", "127.0.0.1:8080")),
		DatabaseURL: strings.TrimSpace(os.Getenv("FALA_DATABASE_URL")),
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("FALA_LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("invalid FALA_LOG_LEVEL: %w", err)
	}

	if cfg.Environment == "" {
		return Config{}, fmt.Errorf("FALA_ENV must not be empty")
	}

	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		return Config{}, fmt.Errorf("invalid FALA_HTTP_ADDR %q: %w", cfg.HTTPAddr, err)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
