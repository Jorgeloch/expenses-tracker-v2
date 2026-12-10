// Package config reads the API settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting the API needs at startup.
type Config struct {
	// Port the HTTP server listens on. Env PORT, default 8080.
	Port string
	// DatabaseURL is the Postgres connection string. Env DATABASE_URL, required.
	DatabaseURL string
	// JWTSecret signs the access tokens (HS256). Env JWT_SECRET, required, at least 32 bytes.
	JWTSecret []byte
	// JWTTTL is how long an access token stays valid. Env JWT_TTL (Go duration), default 15m.
	JWTTTL time.Duration
	// RefreshIdleTTL is how long a refresh token stays valid after it is issued; each refresh
	// issues a new one. Env REFRESH_IDLE_TTL (Go duration), default 24h.
	RefreshIdleTTL time.Duration
	// RefreshMaxTTL is the absolute lifetime of a login's refresh tokens, whatever the
	// activity. Env REFRESH_MAX_TTL (Go duration), default 168h (7 days); at least the idle TTL.
	RefreshMaxTTL time.Duration
	// DocsEnabled serves the OpenAPI doc and Swagger UI at /swagger/v1/index.html.
	// Env DOCS_ENABLED (true/false), default false.
	DocsEnabled bool
	// TrustedProxies are the IPs and CIDRs whose X-Forwarded-For is believed when finding the
	// client address (rate limits). Env TRUSTED_PROXIES (comma separated), default empty: no
	// proxy is trusted and the TCP peer is the client.
	TrustedProxies []string
	// RateLimits cap the attempts on the auth routes (ADR 0034).
	RateLimits RateLimits

	// Imports configures the invoice upload processing.
	Imports ImportConfig
}

// RateLimits are the limits of the auth routes, each "N attempts per window".
type RateLimits struct {
	// LoginIP caps login attempts per client IP. Env RATE_LIMIT_LOGIN_IP, default 20/15m.
	LoginIP Limit
	// LoginEmail caps failed logins per email. Env RATE_LIMIT_LOGIN_EMAIL, default 5/15m.
	LoginEmail Limit
	// RegisterIP caps registrations per client IP. Env RATE_LIMIT_REGISTER_IP, default 5/1h.
	RegisterIP Limit
	// RefreshIP caps refreshes per client IP. Env RATE_LIMIT_REFRESH_IP, default 120/15m.
	RefreshIP Limit
}

// Limit allows Max attempts per Window. Max 0 turns the limit off. The environment format is
// "N/duration" (e.g. "20/15m"), or "0".
type Limit struct {
	Max    int
	Window time.Duration
}

// ImportConfig holds the settings of the invoice import queue and parser.
type ImportConfig struct {
	// ParserDir is the scripts/faturas project. Env FATURAS_DIR, default ../scripts/faturas.
	ParserDir string
	// ParserCommand runs Python in that project. Env FATURAS_CMD, default "uv run python".
	ParserCommand []string
	// Workers is how many invoices are parsed at once. Env IMPORT_WORKERS, default 2.
	Workers int
	// QueueSize is how many uploads may wait for a worker. Env IMPORT_QUEUE_SIZE, default 20.
	QueueSize int
	// Timeout caps one parse. Env IMPORT_TIMEOUT (Go duration), default 60s.
	Timeout time.Duration
	// MaxBytes caps the size of an uploaded PDF. Env IMPORT_MAX_BYTES, default 10 MiB.
	MaxBytes int64
	// TempDir keeps the uploads while they are processed. Env IMPORT_TEMP_DIR, default
	// <os temp dir>/expenses-tracker-imports.
	TempDir string
}

// minSecretBytes is the minimum key size for HS256 (the hash output size).
const minSecretBytes = 32

// Load reads the configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
	}

	var errs []error
	durationEnv := func(key, fallback string, dst *time.Duration) {
		d, err := time.ParseDuration(getEnv(key, fallback))
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("%s must be a positive Go duration", key))
		}
		*dst = d
	}
	durationEnv("JWT_TTL", "15m", &cfg.JWTTTL)
	durationEnv("REFRESH_IDLE_TTL", "24h", &cfg.RefreshIdleTTL)
	durationEnv("REFRESH_MAX_TTL", "168h", &cfg.RefreshMaxTTL)
	if cfg.RefreshIdleTTL > cfg.RefreshMaxTTL {
		errs = append(errs, errors.New("REFRESH_IDLE_TTL must not exceed REFRESH_MAX_TTL"))
	}

	docsEnabled, err := strconv.ParseBool(getEnv("DOCS_ENABLED", "false"))
	if err != nil {
		errs = append(errs, fmt.Errorf("DOCS_ENABLED: %w", err))
	}
	cfg.DocsEnabled = docsEnabled

	cfg.TrustedProxies, err = parseProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		errs = append(errs, err)
	}
	cfg.RateLimits, err = loadRateLimits()
	if err != nil {
		errs = append(errs, err)
	}

	cfg.Imports, err = loadImportConfig()
	if err != nil {
		errs = append(errs, err)
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if len(cfg.JWTSecret) < minSecretBytes {
		errs = append(errs, fmt.Errorf("JWT_SECRET must have at least %d bytes", minSecretBytes))
	}
	return cfg, errors.Join(errs...)
}

// parseProxies splits a comma separated list of IPs and CIDRs, rejecting anything else.
func parseProxies(value string) ([]string, error) {
	var out []string
	for _, p := range strings.Split(value, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(p); err != nil && net.ParseIP(p) == nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q is neither an IP nor a CIDR", p)
		}
		out = append(out, p)
	}
	return out, nil
}

func loadRateLimits() (RateLimits, error) {
	var errs []error
	read := func(key, fallback string) Limit {
		l, err := parseLimit(getEnv(key, fallback))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", key, err))
		}
		return l
	}
	limits := RateLimits{
		LoginIP:    read("RATE_LIMIT_LOGIN_IP", "20/15m"),
		LoginEmail: read("RATE_LIMIT_LOGIN_EMAIL", "5/15m"),
		RegisterIP: read("RATE_LIMIT_REGISTER_IP", "5/1h"),
		RefreshIP:  read("RATE_LIMIT_REFRESH_IP", "120/15m"),
	}
	return limits, errors.Join(errs...)
}

// parseLimit reads "N/duration", or "0" for no limit.
func parseLimit(value string) (Limit, error) {
	if strings.TrimSpace(value) == "0" {
		return Limit{}, nil
	}
	count, window, ok := strings.Cut(value, "/")
	if !ok {
		return Limit{}, errors.New(`must be "N/duration" (e.g. 20/15m), or 0 to turn it off`)
	}
	n, err := strconv.Atoi(strings.TrimSpace(count))
	if err != nil || n < 1 {
		return Limit{}, errors.New("the number of attempts must be a positive integer")
	}
	d, err := time.ParseDuration(strings.TrimSpace(window))
	if err != nil || d <= 0 {
		return Limit{}, errors.New("the window must be a positive Go duration")
	}
	return Limit{Max: n, Window: d}, nil
}

func loadImportConfig() (ImportConfig, error) {
	c := ImportConfig{
		ParserDir:     getEnv("FATURAS_DIR", filepath.Join("..", "scripts", "faturas")),
		ParserCommand: strings.Fields(getEnv("FATURAS_CMD", "uv run python")),
		TempDir:       getEnv("IMPORT_TEMP_DIR", filepath.Join(os.TempDir(), "expenses-tracker-imports")),
	}
	var errs []error
	intEnv := func(key string, fallback int, dst *int) {
		v, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallback)))
		if err != nil || v < 1 {
			errs = append(errs, fmt.Errorf("%s must be a positive integer", key))
		}
		*dst = v
	}
	intEnv("IMPORT_WORKERS", 2, &c.Workers)
	intEnv("IMPORT_QUEUE_SIZE", 20, &c.QueueSize)

	timeout, err := time.ParseDuration(getEnv("IMPORT_TIMEOUT", "60s"))
	if err != nil || timeout <= 0 {
		errs = append(errs, errors.New("IMPORT_TIMEOUT must be a positive Go duration"))
	}
	c.Timeout = timeout

	maxBytes, err := strconv.ParseInt(getEnv("IMPORT_MAX_BYTES", strconv.Itoa(10<<20)), 10, 64)
	if err != nil || maxBytes < 1 {
		errs = append(errs, errors.New("IMPORT_MAX_BYTES must be a positive integer"))
	}
	c.MaxBytes = maxBytes
	return c, errors.Join(errs...)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
