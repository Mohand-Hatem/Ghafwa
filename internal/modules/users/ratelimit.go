package users

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

// Limiter counts attempts. It returns how long to wait, or 0 when allowed.
type Limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (time.Duration, error)
}

const (
	limitWindow = time.Minute
	// perIPLimit covers register and login together; loginLimit is one IP against one email.
	perIPLimit = 20
	loginLimit = 5
)

// allow reports whether the request may go on, and answers it with a 429 if not.
// When the limiter fails the request goes on: a broken Redis must not stop sign in.
func (h *handler) allow(c *gin.Context, key string, limit int) bool {
	if h.limiter == nil {
		return true
	}
	wait, err := h.limiter.Allow(c.Request.Context(), key, limit, limitWindow)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "rate limit unavailable", "error", err)
		return true
	}
	if wait > 0 {
		httpx.TooManyRequests(c, wait)
		c.Abort()
		return false
	}
	return true
}

func (h *handler) limitByIP(c *gin.Context) {
	h.allow(c, "auth:"+c.ClientIP(), perIPLimit)
}
