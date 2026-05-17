// Package config reads runtime configuration from environment variables.
//
// A `.env` file in the working directory is loaded automatically via godotenv
// when present; this lets local development override values without polluting
// the real process environment.
package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the values that drive the running server.
type Config struct {
	// Port is the TCP port the HTTP server listens on (e.g. "8080").
	Port string
	// DatabaseURL is the libpq connection string for PostgreSQL.
	DatabaseURL string
}

// ErrMissingDatabaseURL is returned when DATABASE_URL is not set in the
// environment. Callers should treat this as fatal at startup.
var ErrMissingDatabaseURL = errors.New("DATABASE_URL is required")

// Load reads configuration from the environment. It attempts to load a `.env`
// file from the current working directory first (ignoring "file not found"),
// then validates required values.
func Load() (Config, error) {
	// Best-effort .env load. Missing file is not an error in production where
	// the orchestrator (compose, k8s, etc.) supplies env vars directly.
	_ = godotenv.Load()

	cfg := Config{
		Port:        getEnvDefault("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}
	return cfg, nil
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
