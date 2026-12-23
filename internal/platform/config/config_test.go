package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LOG_FORMAT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("GIN_MODE", "")

	cfg := Load()

	if cfg.Port != "8080" || cfg.LogFormat != "text" || cfg.GinMode != "" {
		t.Errorf("got port %q, log format %q and gin mode %q, want the defaults 8080, text and empty", cfg.Port, cfg.LogFormat, cfg.GinMode)
	}
	if cfg.DatabaseURL != "" {
		t.Error("the database URL must have no default value")
	}
}

func TestLoad_ReadsTheEnvironment(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("GIN_MODE", "release")

	cfg := Load()

	if cfg.Port != "9090" || cfg.LogFormat != "json" || cfg.DatabaseURL != "postgres://example" || cfg.GinMode != "release" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoad_TokenSettings(t *testing.T) {
	t.Setenv("ACCESS_TTL", "")
	t.Setenv("REFRESH_TTL", "")
	if cfg := Load(); cfg.AccessTTL != 30*time.Minute || cfg.RefreshTTL != 168*time.Hour {
		t.Errorf("got %v and %v, want the defaults 30m and 168h", cfg.AccessTTL, cfg.RefreshTTL)
	}

	t.Setenv("ACCESS_TTL", "5m")
	t.Setenv("REFRESH_TTL", "seven days")
	if cfg := Load(); cfg.AccessTTL != 5*time.Minute || cfg.RefreshTTL != 0 {
		t.Errorf("got %v and %v, want 5m and 0 for the unreadable value", cfg.AccessTTL, cfg.RefreshTTL)
	}
}

func TestLoad_CookieIsSecureUnlessTurnedOff(t *testing.T) {
	for value, want := range map[string]bool{"": true, "true": true, "no": true, "false": false} {
		t.Setenv("COOKIE_SECURE", value)
		if got := Load().CookieSecure; got != want {
			t.Errorf("COOKIE_SECURE=%q: got %v, want %v", value, got, want)
		}
	}
}
