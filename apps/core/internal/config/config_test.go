package config

import (
	"log/slog"
	"os"
	"testing"
	"time"
)

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	value, existed := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(key, value)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{"FALA_ENV", "FALA_HTTP_ADDR", "FALA_LOG_LEVEL", "FALA_DATABASE_URL"} {
		unsetEnv(t, key)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Environment != "local" {
		t.Fatalf("Environment = %q, want local", cfg.Environment)
	}
	if cfg.HTTPAddr != "127.0.0.1:8080" {
		t.Fatalf("HTTPAddr = %q, want 127.0.0.1:8080", cfg.HTTPAddr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Fatalf("LogLevel = %v, want info", cfg.LogLevel)
	}
	if cfg.DatabaseURL != "" {
		t.Fatalf("DatabaseURL = %q, want empty", cfg.DatabaseURL)
	}
}

func TestLoadTaskExecutionTimeout(t *testing.T) {
	unsetEnv(t, "FALA_TASK_TIMEOUT_SECONDS")
	cfg, err := Load()
	if err != nil || cfg.TaskExecutionTimeout != 45*time.Second {
		t.Fatalf("default task timeout: cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("FALA_TASK_TIMEOUT_SECONDS", "90")
	cfg, err = Load()
	if err != nil || cfg.TaskExecutionTimeout != 90*time.Second {
		t.Fatalf("configured task timeout: cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("FALA_TASK_TIMEOUT_SECONDS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid task timeout to fail validation")
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	t.Setenv("FALA_LOG_LEVEL", "verbose")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error for invalid log level")
	}

	t.Setenv("FALA_LOG_LEVEL", "info")
	t.Setenv("FALA_HTTP_ADDR", "not-an-address")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error for invalid HTTP address")
	}
}
