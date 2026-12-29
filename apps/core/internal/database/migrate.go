package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Difarft2/Falana-Ai/apps/core/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// Migrate applies all embedded PostgreSQL migrations using the connection URL.
// The migration drivers own their database and source resources, so all of them
// are closed before returning, including on failure.
func Migrate(databaseURL string, logger *slog.Logger) error {
	return runMigrate(databaseURL, "", logger)
}

// MigrateSchema applies embedded migrations inside one dedicated PostgreSQL
// schema by setting search_path for the migration connection and version table.
// It is intended for isolated integration tests and never changes the database
// or role configuration of the server.
func MigrateSchema(databaseURL, schema string, logger *slog.Logger) error {
	if strings.TrimSpace(schema) == "" {
		return fmt.Errorf("migration schema is required")
	}
	return runMigrate(databaseURL, schema, logger)
}

func runMigrate(databaseURL, schema string, logger *slog.Logger) (retErr error) {
	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("create migration source: %w", err)
	}

	var db *sql.DB
	driverConfig := &pgx.Config{}
	if schema != "" {
		poolConfig, parseErr := pgxpool.ParseConfig(databaseURL)
		if parseErr != nil {
			return errors.Join(
				fmt.Errorf("parse database configuration: invalid database URL"),
				wrapCloseError("close migration source", sourceDriver.Close()),
			)
		}
		if poolConfig.ConnConfig.RuntimeParams == nil {
			poolConfig.ConnConfig.RuntimeParams = map[string]string{}
		}
		poolConfig.ConnConfig.RuntimeParams["search_path"] = schema
		db = stdlib.OpenDB(*poolConfig.ConnConfig)
		driverConfig.SchemaName = schema
	} else {
		db, err = sql.Open("pgx", databaseURL)
		if err != nil {
			return errors.Join(
				fmt.Errorf("open migration database connection: %w", err),
				wrapCloseError("close migration source", sourceDriver.Close()),
			)
		}
	}

	databaseDriver, err := pgx.WithInstance(db, driverConfig)
	if err != nil {
		return errors.Join(
			fmt.Errorf("create migration database driver: %w", err),
			wrapCloseError("close migration database", db.Close()),
			wrapCloseError("close migration source", sourceDriver.Close()),
		)
	}

	migrator, err := migrate.NewWithInstance("iofs", sourceDriver, "pgx5", databaseDriver)
	if err != nil {
		return errors.Join(
			fmt.Errorf("create migrator: %w", err),
			wrapCloseError("close migration database", databaseDriver.Close()),
			wrapCloseError("close migration source", sourceDriver.Close()),
		)
	}

	defer func() {
		sourceCloseErr, databaseCloseErr := migrator.Close()
		retErr = errors.Join(
			retErr,
			wrapCloseError("close migration source", sourceCloseErr),
			wrapCloseError("close migration database", databaseCloseErr),
		)
	}()

	if err := migrator.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			logger.Info("database migrations are already up to date")
			return nil
		}
		return fmt.Errorf("apply database migrations: %w", err)
	}

	version, dirty, err := migrator.Version()
	if err != nil {
		return fmt.Errorf("read migration version: %w", err)
	}
	if dirty {
		return fmt.Errorf("database migration version %d is marked dirty", version)
	}

	logger.Info("database migrations applied", "version", version)
	return nil
}

func wrapCloseError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}
