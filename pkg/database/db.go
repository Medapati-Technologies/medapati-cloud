// Package database provides a schema-scoped PostgreSQL connection pool
// shared by every Medapati Cloud service. Each service gets its own
// isolated search_path so no service can accidentally query another
// service's tables (Service Isolation, Architecture Spec §3.3).
package database

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/lib/pq"
)

// Config holds everything needed to open a schema-scoped connection pool.
type Config struct {
	DSN             string        // postgres://user:pass@host:port/db
	SchemaName      string        // e.g. "incident_service" — enforces isolation
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// Connect opens a pool and sets the Postgres search_path to cfg.SchemaName,
// so every query issued through the returned *sql.DB is automatically
// scoped to that service's schema.
func Connect(cfg Config) (*sql.DB, error) {
	if cfg.SchemaName == "" {
		return nil, fmt.Errorf("database: SchemaName is required")
	}

	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("database: open failed: %w", err)
	}

	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("database: ping failed: %w", err)
	}

	// Scope every subsequent query on this pool to the service's own schema.
	setSearchPath := fmt.Sprintf("SET search_path TO %q", cfg.SchemaName)
	if _, err := db.Exec(setSearchPath); err != nil {
		db.Close()
		return nil, fmt.Errorf("database: failed to set search_path: %w", err)
	}

	slog.Info("connected to PostgreSQL",
		"schema", cfg.SchemaName,
		"maxOpenConns", cfg.MaxOpenConns,
		"maxIdleConns", cfg.MaxIdleConns,
	)

	return db, nil
}

// HealthCheck pings the pool. Intended for use by the future pkg/health
// package (see Shared Package Spec §8) to power each service's /health endpoint.
func HealthCheck(db *sql.DB) error {
	if err := db.Ping(); err != nil {
		return fmt.Errorf("database: health check failed: %w", err)
	}
	return nil
}