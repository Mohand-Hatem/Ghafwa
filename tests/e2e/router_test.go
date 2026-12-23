package e2e

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/Mohand-Hatem/ghafwa/internal/app"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/users"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/server"
)

// newRouter builds the whole application with test token settings.
func newRouter(t *testing.T, db *gorm.DB, pinger server.Pinger, logger *slog.Logger) *gin.Engine {
	t.Helper()
	router, err := app.NewRouter(db, pinger, logger, users.Config{
		JWTSecret: strings.Repeat("s", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour,
	}, nil)
	if err != nil {
		t.Fatalf("build the router: %v", err)
	}
	return router
}
