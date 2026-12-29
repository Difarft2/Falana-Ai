//go:build integration

package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/app"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/database"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/httpapi"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/audit"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/auth"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/behavior"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/conversation"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/memory"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/orchestration"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/personality"
	"github.com/Difarft2/Falana-Ai/apps/core/internal/modules/tasks"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// integrationDB is an isolated PostgreSQL schema created for one test.
// Tests are skipped unless FALA_TEST_DATABASE_URL points at a development or
// testing database. No server configuration or existing schema is modified.
type integrationDB struct {
	pool   *pgxpool.Pool
	schema string
}

func openIntegrationDB(t *testing.T) *integrationDB {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("FALA_TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("FALA_TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	adminConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse FALA_TEST_DATABASE_URL: %v", err)
	}
	adminPool, err := pgxpool.NewWithConfig(ctx, adminConfig)
	if err != nil {
		t.Fatalf("connect integration admin pool: %v", err)
	}
	if err := adminPool.Ping(ctx); err != nil {
		adminPool.Close()
		t.Fatalf("ping integration database: %v", err)
	}

	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		adminPool.Close()
		t.Fatalf("generate schema suffix: %v", err)
	}
	schema := fmt.Sprintf("fala_it_%d_%s", time.Now().UnixNano(), hex.EncodeToString(random))
	schemaIdent := pgx.Identifier{schema}.Sanitize()
	if _, err := adminPool.Exec(ctx, "CREATE SCHEMA "+schemaIdent); err != nil {
		adminPool.Close()
		t.Fatalf("create isolated integration schema: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanupCancel()
		_, _ = adminPool.Exec(cleanupCtx, "DROP SCHEMA IF EXISTS "+schemaIdent+" CASCADE")
		adminPool.Close()
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := database.MigrateSchema(dsn, schema, logger); err != nil {
		t.Fatalf("migrate isolated integration schema: %v", err)
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse integration pool config: %v", err)
	}
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("open isolated integration pool: %v", err)
	}
	t.Cleanup(pool.Close)

	var currentSchema string
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&currentSchema); err != nil {
		t.Fatalf("verify search_path: %v", err)
	}
	if currentSchema != schema {
		t.Fatalf("unexpected current schema %q, want %q", currentSchema, schema)
	}
	return &integrationDB{pool: pool, schema: schema}
}

type stubRuntime struct {
	requests []orchestration.RuntimeRequest
}

func (s *stubRuntime) Chat(_ context.Context, req orchestration.RuntimeRequest) (*orchestration.RuntimeResponse, error) {
	s.requests = append(s.requests, req)
	candidates := []orchestration.RuntimeMemoryCandidate{}
	if strings.Contains(strings.ToLower(req.UserMessage), "ingat") {
		candidates = append(candidates, orchestration.RuntimeMemoryCandidate{
			Content: "Owner suka kopi tubruk tanpa gula", Category: "preference",
			Confidence: 0.95, Importance: 7, Explicit: true, Reason: "explicit_remember",
		})
	}
	return &orchestration.RuntimeResponse{
		Content: "Halo! Aku Fala.", Provider: "echo", Model: "echo-1", LatencyMS: 1,
		MemoryCandidates: candidates,
		BehaviorHint:     map[string]any{"tone": "warm"},
	}, nil
}

func (s *stubRuntime) Health(context.Context) error { return nil }

type appStack struct {
	handler       http.Handler
	auth          *auth.Service
	conversations *conversation.Service
	memory        *memory.Service
	personality   *personality.Service
	behavior      *behavior.Service
	orchestration *orchestration.Service
	tasks         *tasks.Service
	audit         *audit.Service
	runtime       *stubRuntime
}

// newAppStack wires a complete application over PostgreSQL repositories.
// Calling it again over the same pool simulates a process restart.
func newAppStack(pool *pgxpool.Pool, runtime *stubRuntime) *appStack {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	auditSvc := audit.NewService(audit.NewPostgresStore(pool))
	authSvc := auth.NewService(auth.NewPostgresRepository(pool), time.Hour)
	conversationSvc := conversation.NewService(conversation.NewPostgresRepository(pool))
	memorySvc := memory.NewService(memory.NewPostgresRepository(pool))
	personalitySvc := personality.NewService(personality.NewPostgresRepository(pool))
	behaviorSvc := behavior.NewService(behavior.NewPostgresRepository(pool))
	orchestrationSvc := orchestration.NewService(orchestration.NewPostgresRepository(pool), runtime)
	taskSvc := tasks.NewService(tasks.NewPostgresRepository(pool))

	application := app.New(app.Dependencies{
		Logger:        logger,
		Version:       "integration",
		DatabaseCheck: pool,
		Auth:          authSvc,
		Conversations: conversationSvc,
		Memory:        memorySvc,
		Personality:   personalitySvc,
		Behavior:      behaviorSvc,
		Orchestration: orchestrationSvc,
		Tasks:         taskSvc,
		Audit:         auditSvc,
		InternalToken: "integration-internal-token",
		SessionTTL:    time.Hour,
	})
	handler := httpapi.NewRouter(logger, pool, application.Register)
	return &appStack{
		handler: handler, auth: authSvc, conversations: conversationSvc,
		memory: memorySvc, personality: personalitySvc, behavior: behaviorSvc,
		orchestration: orchestrationSvc, tasks: taskSvc, audit: auditSvc, runtime: runtime,
	}
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any, headers map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func sessionToken(t *testing.T, h http.Handler, path, pin string) string {
	t.Helper()
	rec, _ := doJSON(t, h, http.MethodPost, path, "", map[string]any{"pin": pin}, nil)
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("%s failed: status=%d body=%s", path, rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "fala_session" {
			return c.Value
		}
	}
	t.Fatalf("no session cookie set by %s", path)
	return ""
}
