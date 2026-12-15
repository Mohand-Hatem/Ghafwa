package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/catalog"
	"github.com/Mohand-Hatem/ghafwa/internal/config"
)

func newRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	catalog.NewProductHandler().RegisterRoutes(api)
	catalog.NewCategoryHandler().RegisterRoutes(api)

	return router
}

func main() {
	cfg := config.Load()

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("listening on %s", listener.Addr())
	if err := run(ctx, listener, newRouter()); err != nil {
		log.Fatal(err)
	}
	log.Println("server stopped gracefully")
}
