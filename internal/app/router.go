// Package app wires the application together: it builds the HTTP router
// and mounts every business module on it.
package app

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "github.com/Mohand-Hatem/ghafwa/docs/swagger" // registers the generated API spec
	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/server"
)

// NewRouter serves the health check at /health, the API docs at /swagger/index.html,
// and every module under /api/v1.
// To add a module, create it here and call its RegisterRoutes on the api group.
func NewRouter(db *gorm.DB, pinger server.Pinger) *gin.Engine {
	router := gin.Default()

	router.GET("/health", server.HealthHandler(pinger))
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	catalog.New(db).RegisterRoutes(api)

	return router
}
