package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger is the only thing the health check needs from the database.
// *sql.DB satisfies it, and tests can use a fake.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// HealthHandler reports whether the app and its database are reachable.
//
// @Summary     Health check
// @Description Returns 200 when the app and the database are reachable, 503 when the database is down.
// @Tags        system
// @Produce     json
// @Success     200 {object} map[string]string
// @Failure     503 {object} map[string]string
// @Router      /health [get]
func HealthHandler(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "database": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "ok"})
	}
}
