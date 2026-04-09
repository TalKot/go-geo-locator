package logger

import (
	"io"
	"log/slog"
	"os"
)

// Logger wraps slog.Logger and serves as the single logging abstraction for the service.
// All components receive a *Logger instead of depending on slog directly,
// making it easy to swap the underlying handler without touching any call sites.
type Logger struct {
	*slog.Logger
}

// New creates the service logger.
//
// TODO: Replace the JSON stdout handler below with a 3rd party log provider
// (e.g. New Relic, Coralogix, Datadog) once the infrastructure is in place.
// The provider's slog.Handler should be constructed here, using credentials
// and endpoint config loaded from the environment, then passed to slog.New().
func New() *Logger {
	handler := slog.NewJSONHandler(os.Stdout, nil)
	return &Logger{slog.New(handler)}
}

// NewDiscard creates a no-op logger used in tests.
func NewDiscard() *Logger {
	return &Logger{slog.New(slog.NewTextHandler(io.Discard, nil))}
}
