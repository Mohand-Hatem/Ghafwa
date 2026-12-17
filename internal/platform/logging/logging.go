// Package logging builds the application logger.
package logging

import (
	"context"
	"log/slog"
	"os"
)

// New returns a logger that writes to stdout: JSON lines for "json" (production),
// readable text for anything else (development). Every line logged with a context
// that carries a request id gets that id.
func New(format string) *slog.Logger {
	var handler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}
	return slog.New(WithRequestID(handler))
}

type requestIDKey struct{}

// ContextWithRequestID returns a copy of ctx that carries the request id.
func ContextWithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestIDFrom returns the request id stored in ctx, or "" when there is none.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// WithRequestID wraps a handler so that each record logged with a context
// carrying a request id also gets a request_id attribute.
func WithRequestID(next slog.Handler) slog.Handler {
	return requestIDHandler{next}
}

type requestIDHandler struct{ slog.Handler }

func (h requestIDHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := RequestIDFrom(ctx); id != "" && !hasAttr(r, "request_id") {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs and WithGroup must re-wrap the result, or the wrapper is lost after logger.With.
func (h requestIDHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return requestIDHandler{h.Handler.WithAttrs(attrs)}
}

func (h requestIDHandler) WithGroup(name string) slog.Handler {
	return requestIDHandler{h.Handler.WithGroup(name)}
}

// hasAttr avoids a duplicate when the caller already logged request_id by hand.
func hasAttr(r slog.Record, key string) bool {
	found := false
	r.Attrs(func(a slog.Attr) bool {
		found = a.Key == key
		return !found
	})
	return found
}
