package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	LogFormat   string // "json" for production, "text" (default) for development
	GinMode     string // "release" for production; empty keeps Gin's default (debug)

	JWTSecret  string        // signs the access tokens
	AccessTTL  time.Duration // how long an access token is valid
	RefreshTTL time.Duration // how long a refresh token is valid

	// CookieSecure sends the refresh cookie over HTTPS only. Turn it off only in local development.
	CookieSecure bool

	RedisURL string // optional: without it sign in is not rate limited

	CloudinaryURL string // optional: without it images cannot be uploaded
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
		// No default for the secret, for the same reason as the database URL.
		JWTSecret:  os.Getenv("JWT_SECRET"),
		AccessTTL:  getDuration("ACCESS_TTL", 30*time.Minute),
		RefreshTTL: getDuration("REFRESH_TTL", 7*24*time.Hour),
		// Anything but "false" keeps it on, so a typo cannot weaken production.
		CookieSecure:  os.Getenv("COOKIE_SECURE") != "false",
		RedisURL:      os.Getenv("REDIS_URL"),
		CloudinaryURL: os.Getenv("CLOUDINARY_URL"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getDuration reads values like "30m" or "168h". A value that cannot be parsed
// becomes 0, which the users module rejects at startup.
func getDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0
	}
	return d
}
