// Package database owns the Workflow Service's PostgreSQL connection
// pool and its minimal, dependency-free migration runner.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	// The pgx stdlib adapter registers the "pgx" driver with
	// database/sql so the rest of the codebase (notably
	// internal/repository) can use the standard *sql.DB interface
	// without depending on pgx directly.
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/config"
)

// Connect opens a PostgreSQL connection pool and verifies
// connectivity with a bounded-time ping before returning -- a service
// that can't reach its database should fail at startup with a clear
// error, not accept traffic it can never actually serve.
func Connect(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("database: open: %w", err)
	}

	// Modest pool sizing appropriate for a single-instance local-dev
	// / Docker Compose deployment. Tuning these for a real production
	// load is out of scope for this foundational implementation.
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("database: ping: %w", err)
	}

	return db, nil
}

// RunMigrations applies every *.up.sql file in migrationsDir that
// hasn't already been recorded in schema_migrations, in filename
// order -- which is why migration files are numbered (0001_, 0002_,
// ...).
//
// ASSUMPTION: no external migration tool (e.g. golang-migrate) is
// specified anywhere in the sprint docs. Rather than add a dependency
// for what is, at this stage, a single migration file, this is a
// small hand-rolled runner: forward-only, transactional per file,
// tracked in its own schema_migrations table. If the project later
// needs down-migrations applied programmatically or concurrent-safe
// locking across multiple service replicas, swapping in
// golang-migrate is a contained change limited to this file.
func RunMigrations(ctx context.Context, db *sql.DB, migrationsDir string) error {
	if err := ensureMigrationsTable(ctx, db); err != nil {
		return err
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("database: read migrations dir %q: %w", migrationsDir, err)
	}

	var upFiles []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".up.sql") {
			upFiles = append(upFiles, e.Name())
		}
	}
	sort.Strings(upFiles)

	for _, filename := range upFiles {
		version := strings.TrimSuffix(filename, ".up.sql")

		applied, err := isApplied(ctx, db, version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			return fmt.Errorf("database: read migration %s: %w", filename, err)
		}

		if err := applyMigration(ctx, db, version, string(sqlBytes)); err != nil {
			return fmt.Errorf("database: apply migration %s: %w", filename, err)
		}
	}
	return nil
}

func ensureMigrationsTable(ctx context.Context, db *sql.DB) error {
	const stmt = `
		CREATE TABLE IF NOT EXISTS workflow_schema_migrations (
			version     VARCHAR(255) PRIMARY KEY,
			applied_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		COMMENT ON TABLE workflow_schema_migrations IS
			'Workflow Service migration versions applied to this database.'`
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		return fmt.Errorf("database: create schema_migrations: %w", err)
	}
	return nil
}

func isApplied(ctx context.Context, db *sql.DB, version string) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM workflow_schema_migrations WHERE version = $1)`, version,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("database: check migration %s: %w", version, err)
	}
	return exists, nil
}

// applyMigration runs one migration file's SQL and records its
// version in the same transaction -- either both happen or neither
// does, so schema_migrations can never disagree with the real schema.
func applyMigration(ctx context.Context, db *sql.DB, version, sqlText string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("database: begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, sqlText); err != nil {
		return fmt.Errorf("database: exec migration: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO workflow_schema_migrations (version) VALUES ($1)`, version); err != nil {
		return fmt.Errorf("database: record migration version: %w", err)
	}
	return tx.Commit()
}
