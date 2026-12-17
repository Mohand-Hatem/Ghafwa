package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mohand-Hatem/ghafwa/internal/app"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/config"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/database"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/server"
)

// Regenerate the API docs after changing any endpoint or any @ comment: go generate ./...
//go:generate swag init -g main.go -d .,../../internal --parseInternal -o ../../docs/swagger

// @title       Ghafwa API
// @version     0.1
// @description Backend API for Ghafwa, an online store for mattresses and bedding.
// @host        localhost:8080
// @BasePath    /
func main() {
	cfg := config.Load()

	// Do not log the URL: it contains the database password.
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("listening on %s", listener.Addr())
	runErr := server.Run(ctx, listener, app.NewRouter(db, sqlDB))

	// Close the database only after the server has finished its in-flight requests.
	if err := sqlDB.Close(); err != nil {
		log.Printf("closing database: %v", err)
	}
	if runErr != nil {
		log.Fatal(runErr)
	}
	log.Println("server stopped gracefully")
}
