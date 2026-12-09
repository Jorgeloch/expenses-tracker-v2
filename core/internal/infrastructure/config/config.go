// Package config reads the API settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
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

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
