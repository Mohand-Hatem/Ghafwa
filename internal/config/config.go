package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
}

// Load reads settings from the environment. A local .env file is optional
// (it does not exist in production), so a missing file is not an error.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port: getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
