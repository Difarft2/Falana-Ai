package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Open creates a PostgreSQL connection pool. Invalid configuration fails fast,
// while a temporary connectivity failure is logged and left for the readiness
// check to report. This keeps the core process and /healthz independent of
// PostgreSQL availability.
// The connection URL is never logged because it may contain credentials.
func Open(ctx context.Context, databaseURL string, logger *slog.Logger) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database configuration: invalid FALA_DATABASE_URL")
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		logger.Warn(
			"PostgreSQL is not reachable at startup; readiness will report unavailable",
			"host", poolConfig.ConnConfig.Host,
			"port", poolConfig.ConnConfig.Port,
			"database", poolConfig.ConnConfig.Database,
			"error", err,
		)
		return pool, nil
	}

	logger.Info(
		"connected to PostgreSQL",
		"host", poolConfig.ConnConfig.Host,
		"port", poolConfig.ConnConfig.Port,
		"database", poolConfig.ConnConfig.Database,
	)

	return pool, nil
}
