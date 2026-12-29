package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contains runtime configuration loaded from environment variables.
// Secrets are never hard-coded and are supplied through the environment.
type Config struct {
	Environment          string
	HTTPAddr             string
	LogLevel             slog.Level
	DatabaseURL          string
	AIRuntimeURL         string
	InternalToken        string
	SessionCookieSecure  bool
	SessionTTL           time.Duration
	TaskWorkerEnabled    bool
	TaskPollInterval     time.Duration
	TaskExecutionTimeout time.Duration
}

// Load reads FALA core configuration from the process environment.
func Load() (Config, error) {
	cfg := Config{
		Environment:          strings.TrimSpace(getEnv("FALA_ENV", "local")),
		HTTPAddr:             strings.TrimSpace(getEnv("FALA_HTTP_ADDR", "127.0.0.1:8080")),
		DatabaseURL:          strings.TrimSpace(os.Getenv("FALA_DATABASE_URL")),
		AIRuntimeURL:         strings.TrimRight(strings.TrimSpace(getEnv("FALA_AI_RUNTIME_URL", "http://127.0.0.1:8001")), "/"),
		InternalToken:        strings.TrimSpace(os.Getenv("FALA_INTERNAL_SERVICE_TOKEN")),
		SessionCookieSecure:  parseBool("FALA_COOKIE_SECURE", false),
		SessionTTL:           24 * time.Hour,
		TaskWorkerEnabled:    parseBool("FALA_TASK_WORKER_ENABLED", true),
		TaskPollInterval:     time.Second,
		TaskExecutionTimeout: 45 * time.Second,
	}

	if raw := strings.TrimSpace(os.Getenv("FALA_TASK_TIMEOUT_SECONDS")); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 1 || seconds > 600 {
			return Config{}, fmt.Errorf("FALA_TASK_TIMEOUT_SECONDS must be an integer between 1 and 600")
		}
		cfg.TaskExecutionTimeout = time.Duration(seconds) * time.Second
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

	if cfg.AIRuntimeURL == "" || !strings.HasPrefix(cfg.AIRuntimeURL, "http://") && !strings.HasPrefix(cfg.AIRuntimeURL, "https://") {
		return Config{}, fmt.Errorf("invalid FALA_AI_RUNTIME_URL: must be an http(s) URL")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func parseBool(key string, fallback bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return parsed
}
