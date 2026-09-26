// Package config loads Workflow Service configuration from environment
// variables, following the shared Medapati Cloud service template
// established in Sprint 00 (config loading, structured logging, health
// endpoint).
//
// Simple Over Clever: plain os.Getenv with sane local-dev defaults.
// No external config library -- every other Medapati Cloud service reads
// its configuration the same way, so this stays easy to reason about.
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds every environment-driven setting the Workflow Service
// needs to start.
type Config struct {
	// ServiceName identifies this service in logs and in the
	// "source" field of every published event.
	ServiceName string

	// Port is the HTTP port the service listens on.
	Port string

	// DatabaseURL is the PostgreSQL connection string, read from the
	// shared DB_URL variable (Shared Keywords, Variables & Contracts
	// Reference, section 4).
	// Example: postgres://medapati:secret@postgres:5432/medapati_cloud?sslmode=disable
	DatabaseURL string

	// NATSURL is the address of the NATS server used for event
	// publishing and subscription on the shared "events.workflow" /
	// "events.impact" subjects (section 3 of the same reference).
	NATSURL string

	// LogLevel controls structured log verbosity: debug | info | warn | error.
	LogLevel string

	// MigrationsPath is the filesystem directory containing this
	// service's *.up.sql / *.down.sql migration files, applied at
	// startup by internal/database.RunMigrations.
	MigrationsPath string

	// Environment is "local", "docker", or "test" -- used only for
	// cosmetic log context, never for branching business logic. Read
	// from the shared ENV variable (Shared Keywords, Variables &
	// Contracts Reference, section 4).
	Environment string
}

// Load reads configuration from the environment. Required variables
// that are missing fail fast at startup rather than surfacing as a
// confusing runtime error later -- this matches the platform's
// "Observable By Default" principle: a service that can't start should
// say exactly why.
func Load() (*Config, error) {
	// Load this service's own .env (PORT only) first, then the shared
	// root .env created from Core Team's .env.example (DB_URL,
	// NATS_URL). godotenv.Load never overwrites a variable that is
	// already set, so PORT stays service-specific while DB_URL/NATS_URL
	// come from the one shared source. Paths are relative to this
	// module's own directory (services/workflow/workflow-service),
	// since it's a separate Go module and must be run from within its
	// own tree. Both calls are ignored on error: in Docker, neither
	// file exists in the container and the real values arrive as
	// actual environment variables set by docker-compose.yml instead.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../../.env")

	cfg := &Config{
		ServiceName: getEnv("SERVICE_NAME", "workflow-service"),
		// 8087 is workflow-service's assigned port in the shared
		// port-allocation table (section 4 of the Shared Keywords,
		// Variables & Contracts Reference) -- every service must use
		// a unique port or two services on the same port will crash.
		Port: getEnv("PORT", "8087"),
		// DB_URL, not DATABASE_URL: the shared env var name. No local
		// fallback default -- per "Observable By Default", a missing
		// DB_URL should fail loudly in validate() below, not silently
		// connect to the wrong database with a guessed credential.
		DatabaseURL:    getEnv("DB_URL", ""),
		NATSURL:        getEnv("NATS_URL", ""),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		MigrationsPath: getEnv("MIGRATIONS_PATH", "./migrations/workflow_service"),
		// ENV, not ENVIRONMENT: the shared env var name.
		Environment: getEnv("ENV", "local"),
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	return cfg, nil
}

// validate performs minimal sanity checks. It intentionally does not
// try to open a database or NATS connection -- that belongs to the
// database and events packages, not config.
func (c *Config) validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DB_URL must not be empty")
	}
	if c.NATSURL == "" {
		return fmt.Errorf("NATS_URL must not be empty")
	}
	if c.Port == "" {
		return fmt.Errorf("PORT must not be empty")
	}
	return nil
}

// getEnv returns the value of the given environment variable, or the
// fallback if it is unset or empty.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
