package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/config"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/database"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/logging"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fala-migrate failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(cfg.LogLevel, cfg.Environment, "fala-migrate")
	slog.SetDefault(logger)

	if cfg.DatabaseURL == "" {
		return fmt.Errorf("FALA_DATABASE_URL is required to run database migrations")
	}

	return database.Migrate(cfg.DatabaseURL, logger)
}
