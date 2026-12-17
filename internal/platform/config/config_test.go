package config

import "testing"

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
