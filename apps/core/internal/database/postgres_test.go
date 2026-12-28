package database

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestOpenRejectsInvalidDatabaseURLWithoutLeakingIt(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	invalidURL := "postgres://fala_app:supersecret@[::1/fala?sslmode=disable"

	pool, err := Open(context.Background(), invalidURL, logger)
	if err == nil {
		pool.Close()
		t.Fatal("Open() error = nil, want configuration error")
	}
	if strings.Contains(err.Error(), "supersecret") || strings.Contains(err.Error(), invalidURL) {
		t.Fatalf("Open() error leaked the database URL: %v", err)
	}
}
