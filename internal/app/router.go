// Package app wires the application together: it builds the HTTP router
// and mounts every business module on it.
package app

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "github.com/Mohand-Hatem/ghafwa/docs/swagger" // registers the generated API spec
	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/users"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/server"
)

// newEngine creates the engine with the middleware every route goes through.
// Order matters: the id exists before anything logs, and the access log
// wraps Recovery so it still records the 500 that a panic turns into.
func newEngine(logger *slog.Logger) *gin.Engine {
	router := gin.New()
	// Gin trusts X-Forwarded-For from anyone by default, which lets a caller fake
	// its IP and pass the rate limit. Set the proxy addresses here once there is one.
	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err) // cannot fail for nil
	}
	router.Use(httpx.RequestID(), httpx.AccessLog(logger), httpx.Recovery(logger))
	return router
}

// NewRouter serves the health check at /health, the API docs at /swagger/index.html,
// and every module under /api/v1.
// To add a module, create it here and call its RegisterRoutes on the api group.
func NewRouter(db *gorm.DB, pinger server.Pinger, logger *slog.Logger, auth users.Config) (*gin.Engine, error) {
	accounts, err := users.New(db, auth)
	if err != nil {
		return nil, err
	}

	router := newEngine(logger)

	router.GET("/health", server.HealthHandler(pinger))
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	catalog.New(db).RegisterRoutes(api)
	accounts.RegisterRoutes(api)

	return router, nil
}
