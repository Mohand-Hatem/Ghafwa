// Package logging builds the application logger.
package logging

import (
	"log/slog"
	"os"
)

// New returns a logger that writes to stdout: JSON lines for "json" (production),
// readable text for anything else (development).
func New(format string) *slog.Logger {
	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
