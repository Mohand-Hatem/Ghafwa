package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	LogFormat   string // "json" for production, "text" (default) for development
	GinMode     string // "release" for production; empty keeps Gin's default (debug)
}

// Load reads settings from the environment. A local .env file is optional
// (it does not exist in production), so a missing file is not an error.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port: getEnv("PORT", "8080"),
		// No default on purpose: a password must never live in the code.
		DatabaseURL: os.Getenv("DATABASE_URL"),
		LogFormat:   getEnv("LOG_FORMAT", "text"),
		GinMode:     os.Getenv("GIN_MODE"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
