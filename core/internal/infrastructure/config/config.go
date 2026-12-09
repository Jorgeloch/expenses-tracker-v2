// Package config reads the API settings from environment variables.
package config

import (
	"errors"
	"fmt"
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
	// JWTTTL is how long an access token stays valid. Env JWT_TTL (Go duration), default 24h.
	JWTTTL time.Duration
	// DocsEnabled serves the OpenAPI doc and Swagger UI at /swagger/v1/index.html.
	// Env DOCS_ENABLED (true/false), default true.
	DocsEnabled bool

	// Imports configures the invoice upload processing.
	Imports ImportConfig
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

	ttl, err := time.ParseDuration(getEnv("JWT_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("JWT_TTL: %w", err)
	}
	cfg.JWTTTL = ttl

	docsEnabled, err := strconv.ParseBool(getEnv("DOCS_ENABLED", "true"))
	if err != nil {
		return Config{}, fmt.Errorf("DOCS_ENABLED: %w", err)
	}
	cfg.DocsEnabled = docsEnabled

	var errs []error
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
	if cfg.JWTTTL <= 0 {
		errs = append(errs, errors.New("JWT_TTL must be positive"))
	}
	return cfg, errors.Join(errs...)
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
