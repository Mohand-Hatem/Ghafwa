package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/app"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/users"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/cloudinary"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/config"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/database"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/logging"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/ratelimit"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/server"
)

// Regenerate the API docs after changing any endpoint or any @ comment: go generate ./...
//go:generate swag init -g main.go -d .,../../internal --parseInternal -o ../../docs/swagger

// @title       Ghafwa API
// @version     0.1
// @description Backend API for Ghafwa, an online store for mattresses and bedding.
// @host        localhost:8080
// @BasePath    /
//
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Type "Bearer " followed by the access token.
func main() {
	cfg := config.Load()

	logger := logging.New(cfg.LogFormat)
	slog.SetDefault(logger) // so libraries that use the standard log package also go through slog
	if cfg.GinMode != "" {
		gin.SetMode(cfg.GinMode) // release mode also silences Gin's startup banner, which is not JSON
	}

	// Do not log the URL: it contains the database password.
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		fatal(logger, "connect to the database", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		fatal(logger, "get the database handle", err)
	}

	auth := users.Config{
		JWTSecret:    cfg.JWTSecret,
		AccessTTL:    cfg.AccessTTL,
		RefreshTTL:   cfg.RefreshTTL,
		CookieSecure: cfg.CookieSecure,
	}
	if cfg.RedisURL == "" {
		logger.Warn("REDIS_URL is not set: sign in is not rate limited")
	} else {
		limiter, err := ratelimit.Connect(cfg.RedisURL)
		if err != nil {
			fatal(logger, "set up the rate limit", err)
		}
		defer func() { _ = limiter.Close() }()
		if err := limiter.Ping(context.Background()); err != nil {
			logger.Warn("Redis is unreachable: sign in is not rate limited until it is back", "error", err)
		}
		auth.Limiter = limiter
	}

	var images catalog.ImageStorage
	if cfg.CloudinaryURL == "" {
		logger.Warn("CLOUDINARY_URL is not set: image upload is off")
	} else {
		storage, err := cloudinary.New(cfg.CloudinaryURL)
		if err != nil {
			fatal(logger, "set up image upload", err)
		}
		images = storage
	}

	router, err := app.NewRouter(db, sqlDB, logger, auth, images)
	if err != nil {
		fatal(logger, "build the router", err)
	}

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		fatal(logger, "listen on the port", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("listening", "addr", listener.Addr().String())
	runErr := server.Run(ctx, listener, router)

	// Close the database only after the server has finished its in-flight requests.
	if err := sqlDB.Close(); err != nil {
		logger.Error("close the database", "error", err)
	}
	if runErr != nil {
		fatal(logger, "run the server", runErr)
	}
	logger.Info("server stopped gracefully")
}

// fatal logs the error and exits. os.Exit skips deferred calls, so it is only used for startup and shutdown failures.
func fatal(logger *slog.Logger, message string, err error) {
	logger.Error(message, "error", err)
	os.Exit(1)
}
