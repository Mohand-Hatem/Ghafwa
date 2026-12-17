package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/logging"
)

// RequestIDHeader carries the request id, in the request and in the response.
const RequestIDHeader = "X-Request-ID"

const requestIDKey = "request_id"

// A client may send its own id, but only a plain one: anything else could forge log lines.
var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// RequestID gives every request an id, so one request can be followed across the logs.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !safeRequestID.MatchString(id) {
			id = newRequestID()
		}
		c.Set(requestIDKey, id)
		// The same id in the request context reaches the store and GORM, so their logs carry it too.
		c.Request = c.Request.WithContext(logging.ContextWithRequestID(c.Request.Context(), id))
		c.Header(RequestIDHeader, id)
		c.Next()
	}
}

// RequestIDFrom returns the id of the current request, or "" when RequestID did not run.
func RequestIDFrom(c *gin.Context) string {
	return c.GetString(requestIDKey)
}

func newRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the system random source failing is not recoverable
	}
	return hex.EncodeToString(b)
}

// AccessLog writes one log line per request, after it finishes.
// It logs the route pattern (/products/:id), never the raw path or the query string,
// because those can hold personal data or tokens.
func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		status := c.Writer.Status()
		logger.Log(c.Request.Context(), levelFor(status), "request",
			"request_id", RequestIDFrom(c),
			"method", c.Request.Method,
			"route", route,
			"status", status,
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
			"client_ip", c.ClientIP(),
		)
	}
}

func levelFor(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}

// Recovery turns a panic into a 500 with the shared error shape.
// The panic and its stack go to the log; the client sees nothing about them.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	// Gin's own panic printer is turned off (io.Discard): we log through slog instead.
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		logger.Error("panic recovered",
			"request_id", RequestIDFrom(c),
			"method", c.Request.Method,
			"route", c.FullPath(),
			"panic", fmt.Sprint(recovered),
			"stack", string(debug.Stack()),
		)
		c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorBody{Error: ErrorDetail{
			Code:    CodeInternal,
			Message: "internal server error",
		}})
	})
}
