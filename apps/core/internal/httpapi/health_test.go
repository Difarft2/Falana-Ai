package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(context.Context) error {
	return s.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name   string
		pinger Pinger
	}{
		{name: "database not configured", pinger: nil},
		{name: "database available", pinger: stubPinger{}},
		{name: "database unavailable", pinger: stubPinger{err: errors.New("unavailable")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(testLogger(), tt.pinger)
			req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			var body healthResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Status != "ok" || body.Service != "fala-core" {
				t.Fatalf("body = %+v, want status ok service fala-core", body)
			}
		})
	}
}

func TestReadiness(t *testing.T) {
	tests := []struct {
		name         string
		pinger       Pinger
		wantStatus   int
		wantState    string
		wantDatabase string
	}{
		{
			name:         "database not configured",
			pinger:       nil,
			wantStatus:   http.StatusServiceUnavailable,
			wantState:    "not_ready",
			wantDatabase: "not_configured",
		},
		{
			name:         "database available",
			pinger:       stubPinger{},
			wantStatus:   http.StatusOK,
			wantState:    "ready",
			wantDatabase: "ok",
		},
		{
			name:         "database unavailable",
			pinger:       stubPinger{err: errors.New("unavailable")},
			wantStatus:   http.StatusServiceUnavailable,
			wantState:    "not_ready",
			wantDatabase: "unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(testLogger(), tt.pinger)
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			var body healthResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Status != tt.wantState {
				t.Fatalf("status = %q, want %q", body.Status, tt.wantState)
			}
			if body.Checks["database"] != tt.wantDatabase {
				t.Fatalf("checks.database = %q, want %q", body.Checks["database"], tt.wantDatabase)
			}
		})
	}
}
