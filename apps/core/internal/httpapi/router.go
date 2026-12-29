package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Pinger is the minimal database contract required by readiness checks.
type Pinger interface {
	Ping(ctx context.Context) error
}

// RouteRegistrar mounts domain routes onto the platform router without making
// the platform package depend on domain modules.
type RouteRegistrar func(r chi.Router)

// NewRouter builds the HTTP handler for the core service. Extra registrars are
// mounted after platform middleware and health endpoints.
func NewRouter(logger *slog.Logger, db Pinger, registrars ...RouteRegistrar) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders)
	r.Use(requestLogger(logger))

	r.Get("/healthz", handleHealth)
	r.Get("/readyz", handleReadiness(logger, db))

	for _, register := range registrars {
		if register != nil {
			register(r)
		}
	}

	return r
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// requestLogger logs HTTP requests with timing and request ID. It intentionally
// excludes headers, query strings and bodies so credentials never reach logs.
func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(wrapped, r)

			logger.Info(
				"http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.Status(),
				"bytes", wrapped.BytesWritten(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}
