package config_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/config"
)

func setRequired(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/x")
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
}

func TestImportDefaults(t *testing.T) {
	setRequired(t)
	for _, k := range []string{"FATURAS_DIR", "FATURAS_CMD", "IMPORT_WORKERS", "IMPORT_QUEUE_SIZE", "IMPORT_TIMEOUT", "IMPORT_MAX_BYTES"} {
		t.Setenv(k, "")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	c := cfg.Imports
	if !slices.Equal(c.ParserCommand, []string{"uv", "run", "python"}) || c.Workers != 2 || c.QueueSize != 20 ||
		c.Timeout != time.Minute || c.MaxBytes != 10<<20 || !strings.HasSuffix(c.ParserDir, "scripts/faturas") {
		t.Errorf("defaults = %+v", c)
	}
}

func TestImportSettings(t *testing.T) {
	setRequired(t)
	t.Setenv("FATURAS_CMD", "python3  -X utf8")
	t.Setenv("IMPORT_WORKERS", "4")
	t.Setenv("IMPORT_TIMEOUT", "90s")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if c := cfg.Imports; !slices.Equal(c.ParserCommand, []string{"python3", "-X", "utf8"}) || c.Workers != 4 || c.Timeout != 90*time.Second {
		t.Errorf("settings = %+v", c)
	}

	for key, value := range map[string]string{"IMPORT_WORKERS": "0", "IMPORT_QUEUE_SIZE": "x", "IMPORT_TIMEOUT": "-1s", "IMPORT_MAX_BYTES": "0"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("%s=%s: err = %v", key, value, err)
			}
		})
	}
}

// clearAuthEnv empties the variables of the session, rate limit and docs settings, so a
// test sees the defaults whatever the shell has.
func clearAuthEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"JWT_TTL", "REFRESH_IDLE_TTL", "REFRESH_MAX_TTL", "DOCS_ENABLED", "TRUSTED_PROXIES",
		"RATE_LIMIT_LOGIN_IP", "RATE_LIMIT_LOGIN_EMAIL", "RATE_LIMIT_REGISTER_IP", "RATE_LIMIT_REFRESH_IP",
	} {
		t.Setenv(k, "")
	}
}

func TestSessionAndSecurityDefaults(t *testing.T) {
	setRequired(t)
	clearAuthEnv(t)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTTTL != 15*time.Minute || cfg.RefreshIdleTTL != 24*time.Hour || cfg.RefreshMaxTTL != 168*time.Hour {
		t.Errorf("TTLs = %v / %v / %v, want 15m / 24h / 168h", cfg.JWTTTL, cfg.RefreshIdleTTL, cfg.RefreshMaxTTL)
	}
	if cfg.DocsEnabled {
		t.Error("Swagger UI must be off by default")
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("TrustedProxies = %v, want none (trust nobody)", cfg.TrustedProxies)
	}
	want := config.RateLimits{
		LoginIP:    config.Limit{Max: 20, Window: 15 * time.Minute},
		LoginEmail: config.Limit{Max: 5, Window: 15 * time.Minute},
		RegisterIP: config.Limit{Max: 5, Window: time.Hour},
		RefreshIP:  config.Limit{Max: 120, Window: 15 * time.Minute},
	}
	if cfg.RateLimits != want {
		t.Errorf("RateLimits = %+v, want %+v", cfg.RateLimits, want)
	}
}

func TestSessionAndSecuritySettings(t *testing.T) {
	setRequired(t)
	clearAuthEnv(t)
	t.Setenv("JWT_TTL", "20s")
	t.Setenv("REFRESH_IDLE_TTL", "2h")
	t.Setenv("REFRESH_MAX_TTL", "48h")
	t.Setenv("DOCS_ENABLED", "true")
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1, ::1,10.0.0.0/8")
	t.Setenv("RATE_LIMIT_LOGIN_IP", "10000/1m")
	t.Setenv("RATE_LIMIT_LOGIN_EMAIL", "0")
	t.Setenv("RATE_LIMIT_REGISTER_IP", "3/30s")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTTTL != 20*time.Second || cfg.RefreshIdleTTL != 2*time.Hour || cfg.RefreshMaxTTL != 48*time.Hour || !cfg.DocsEnabled {
		t.Errorf("settings = %+v", cfg)
	}
	if !slices.Equal(cfg.TrustedProxies, []string{"127.0.0.1", "::1", "10.0.0.0/8"}) {
		t.Errorf("TrustedProxies = %v", cfg.TrustedProxies)
	}
	if cfg.RateLimits.LoginIP != (config.Limit{Max: 10000, Window: time.Minute}) ||
		cfg.RateLimits.RegisterIP != (config.Limit{Max: 3, Window: 30 * time.Second}) {
		t.Errorf("RateLimits = %+v", cfg.RateLimits)
	}
	if cfg.RateLimits.LoginEmail.Max != 0 {
		t.Errorf("0 must disable the limit, got %+v", cfg.RateLimits.LoginEmail)
	}
}

func TestSessionAndSecurityValidation(t *testing.T) {
	tests := map[string]struct{ key, value string }{
		"jwt ttl zero":          {"JWT_TTL", "0s"},
		"idle ttl negative":     {"REFRESH_IDLE_TTL", "-1h"},
		"idle ttl not a number": {"REFRESH_IDLE_TTL", "soon"},
		"max ttl zero":          {"REFRESH_MAX_TTL", "0s"},
		"idle above max":        {"REFRESH_IDLE_TTL", "200h"}, // default max is 168h
		"bad proxy":             {"TRUSTED_PROXIES", "127.0.0.1,not-an-ip"},
		"bad cidr":              {"TRUSTED_PROXIES", "10.0.0.0/99"},
		"limit without window":  {"RATE_LIMIT_LOGIN_IP", "20"},
		"limit not a number":    {"RATE_LIMIT_LOGIN_EMAIL", "x/15m"},
		"limit negative":        {"RATE_LIMIT_REGISTER_IP", "-1/1h"},
		"limit bad window":      {"RATE_LIMIT_REFRESH_IP", "5/soon"},
		"limit zero window":     {"RATE_LIMIT_LOGIN_IP", "5/0s"},
		"docs not a bool":       {"DOCS_ENABLED", "maybe"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setRequired(t)
			clearAuthEnv(t)
			t.Setenv(tt.key, tt.value)
			if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("%s=%s: err = %v, want an error naming the variable", tt.key, tt.value, err)
			}
		})
	}
}
