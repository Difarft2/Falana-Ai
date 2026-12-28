package logging

import (
	"log/slog"
	"os"
)

// New creates the structured JSON logger used by FALA core processes.
func New(level slog.Level, environment, service string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})

	return slog.New(handler).With(
		"service", service,
		"environment", environment,
	)
}
