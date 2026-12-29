package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/app"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/config"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/database"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/logging"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/audit"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/auth"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/behavior"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/conversation"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/orchestration"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/personality"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/tasks"
	"github.com/jackc/pgx/v5/pgxpool"
)

const serviceVersion = "0.2.0"

func main() {
	if err := run(); err != nil {
		slog.Error("fala-core failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(cfg.LogLevel, cfg.Environment, "fala-core")
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var pool *pgxpool.Pool
	var pinger httpapi.Pinger

	if cfg.DatabaseURL != "" {
		connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		pool, err = database.Open(connectCtx, cfg.DatabaseURL, logger)
		cancel()
		if err != nil {
			return err
		}
		defer pool.Close()
		pinger = pool
	} else {
		logger.Warn("FALA_DATABASE_URL is not set; using in-memory local repositories (data will not persist across restarts)")
	}

	if cfg.InternalToken == "" {
		logger.Warn("FALA_INTERNAL_SERVICE_TOKEN is not set; internal endpoints are fail-closed and AI runtime calls will lack service authentication")
	}

	// Wire repositories: PostgreSQL is the production boundary; the in-memory
	// fallback only exists so local development can run without a database.
	var (
		authRepo          auth.Repository
		conversationRepo  conversation.Repository
		memoryRepo        memory.Repository
		personalityRepo   personality.Repository
		behaviorRepo      behavior.Repository
		orchestrationRepo orchestration.Repository
		tasksRepo         tasks.Repository
		auditStore        audit.Store
	)
	if pool != nil {
		authRepo = auth.NewPostgresRepository(pool)
		conversationRepo = conversation.NewPostgresRepository(pool)
		memoryRepo = memory.NewPostgresRepository(pool)
		personalityRepo = personality.NewPostgresRepository(pool)
		behaviorRepo = behavior.NewPostgresRepository(pool)
		orchestrationRepo = orchestration.NewPostgresRepository(pool)
		tasksRepo = tasks.NewPostgresRepository(pool)
		auditStore = audit.NewPostgresStore(pool)
	} else {
		authRepo = auth.NewMemoryRepository()
		conversationRepo = conversation.NewMemoryRepository()
		memoryRepo = memory.NewMemoryRepository()
		personalityRepo = personality.NewMemoryRepository()
		behaviorRepo = behavior.NewMemoryRepository()
		orchestrationRepo = orchestration.NewMemoryRepository()
		tasksRepo = tasks.NewMemoryRepository()
		auditStore = audit.NewMemoryStore()
	}

	runtimeClient := orchestration.NewHTTPRuntimeClient(cfg.AIRuntimeURL, cfg.InternalToken)
	auditService := audit.NewService(auditStore)
	authService := auth.NewService(authRepo, cfg.SessionTTL)
	conversationService := conversation.NewService(conversationRepo)
	memoryService := memory.NewService(memoryRepo)
	personalityService := personality.NewService(personalityRepo)
	behaviorService := behavior.NewService(behaviorRepo)
	orchestrationService := orchestration.NewService(orchestrationRepo, runtimeClient)
	taskService := tasks.NewService(tasksRepo)

	application := app.New(app.Dependencies{
		Logger:          logger,
		Version:         serviceVersion,
		DatabaseCheck:   pinger,
		Auth:            authService,
		Conversations:   conversationService,
		Memory:          memoryService,
		Personality:     personalityService,
		Behavior:        behaviorService,
		Orchestration:   orchestrationService,
		Tasks:           taskService,
		Audit:           auditService,
		InternalToken:   cfg.InternalToken,
		SecureCookies:   cfg.SessionCookieSecure,
		SessionTTL:      cfg.SessionTTL,
		TaskWorkerReady: cfg.TaskWorkerEnabled,
	})

	if cfg.TaskWorkerEnabled {
		go func() {
			logger.Info("background task worker started", "poll_interval", cfg.TaskPollInterval.String())
			taskService.Run(ctx, cfg.TaskPollInterval)
			logger.Info("background task worker stopped")
		}()
	}

	router := httpapi.NewRouter(logger, pinger, application.Register)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("starting FALA core HTTP server", "addr", cfg.HTTPAddr, "environment", cfg.Environment)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		logger.Info("shutting down FALA core HTTP server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful HTTP shutdown failed; forcing connections closed", "error", err)
			if closeErr := server.Close(); closeErr != nil {
				return errors.Join(
					fmt.Errorf("shutdown HTTP server: %w", err),
					fmt.Errorf("close HTTP server: %w", closeErr),
				)
			}
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		return nil
	}
}
