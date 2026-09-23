package migration

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// Workflow definition (migration.yml)
// ---------------------------------------------------------------------------

type Workflow struct {
	Migration struct {
		Steps []Step `yaml:"steps"`
	} `yaml:"migration"`
}

type Step struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
}

// ---------------------------------------------------------------------------
// Changelog — one JSON entry per step, per run.
// ---------------------------------------------------------------------------

type ChangelogEntry struct {
	RunID           string `json:"run_id"`
	Service         string `json:"service"`
	Path            string `json:"path"`
	MigrationsTable string `json:"migrations_table"`
	Direction       string `json:"direction"`
	VersionBefore   *uint  `json:"version_before"`
	VersionAfter    *uint  `json:"version_after"`
	Status          string `json:"status"` // "applied" | "no_change" | "failed"
	Error           string `json:"error,omitempty"`
	StartedAt       string `json:"started_at"`
	CompletedAt     string `json:"completed_at"`
	TriggeredBy     string `json:"triggered_by"`
	Commit          string `json:"commit"`
}

const (
	workflowFile  = "migrations/workflow/migration.yml"
	historyDir    = "migrations/history"
	changelogFile = "migrations/history/changelog.json"

	// Fixed key for a pipeline-wide Postgres advisory lock. Any int64
	// works as long as it's constant and not reused for anything else.
	// This is what actually enforces ordering under concurrency: without
	// it, two pipeline runs (a retry and a manual dispatch, say) could
	// interleave steps and, for example, start migrating a downstream
	// service before an upstream one it depends on has finished.
	pipelineLockKey int64 = 84701923650123
)

func Run() error {
	direction := getEnvDefault("MIGRATION_DIRECTION", "up")
	stepsBackRaw := getEnvDefault("MIGRATION_STEPS", "1")

	workflow, err := loadWorkflow()
	if err != nil {
		return fmt.Errorf("failed to load migration workflow: %w", err)
	}

	steps := workflow.Migration.Steps
	if len(steps) == 0 {
		return errors.New("no migration steps defined in " + workflowFile)
	}

	// Rolling back mirrors rolling forward: if `common` must apply first
	// going up (because later services depend on it), it must be the
	// last thing torn down going back down.
	if direction == "down" {
		steps = reverseSteps(steps)
	}

	// All services live in ONE database, distinguished by their own
	// tables — so there is exactly one connection for the whole run,
	// not one per service.
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	release, err := acquirePipelineLock(db)
	if err != nil {
		return fmt.Errorf("failed to acquire pipeline lock: %w", err)
	}
	defer release()

	runID := getEnvDefault("GITHUB_RUN_ID", fmt.Sprintf("local-%d", time.Now().Unix()))
	triggeredBy := getEnvDefault("GITHUB_ACTOR", "local")
	commit := getEnvDefault("GITHUB_SHA", "unknown")

	var entries []ChangelogEntry

	// A plain, synchronous for-loop is the actual ordering guarantee:
	// no goroutines, no matrix parallelism. Step N+1 never starts until
	// step N has either fully succeeded or the run has already aborted.
	for _, step := range steps {
		entry, stepErr := runStep(db, step, direction, stepsBackRaw, runID, triggeredBy, commit)
		entries = append(entries, entry)

		// Flush after every step, not just at the end, so a failed run
		// still leaves an accurate record of what actually happened.
		if flushErr := flushChangelog(runID, entries); flushErr != nil {
			fmt.Printf("warning: failed to write changelog: %v\n", flushErr)
		}

		if stepErr != nil {
			return fmt.Errorf("migration failed for %s: %w", step.Name, stepErr)
		}

		fmt.Printf("Completed %s migrations for %s\n", direction, step.Name)
	}

	fmt.Println("All migrations completed successfully, in order.")
	return nil
}

// runStep applies (or rolls back) one service's migrations. All services
// share the single *sql.DB passed in, but each gets its OWN migrations
// tracking table — schema_migrations_<service> instead of the default
// shared schema_migrations. Without this, every service's version counter
// would collide in one table: service A recording version 3 would make
// golang-migrate think service B (independently versioned, starting at 1)
// was already past its own first migration.
func runStep(db *sql.DB, step Step, direction, stepsBackRaw, runID, triggeredBy, commit string) (ChangelogEntry, error) {
	migrationsTable := fmt.Sprintf("schema_migrations_%s", step.Name)

	entry := ChangelogEntry{
		RunID:           runID,
		Service:         step.Name,
		Path:            step.Path,
		MigrationsTable: migrationsTable,
		Direction:       direction,
		StartedAt:       stamp(),
		TriggeredBy:     triggeredBy,
		Commit:          commit,
	}
	// Skip services that do not have any migration files.
	hasMigrations := false

	err := filepath.WalkDir(step.Path, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if !d.IsDir() && filepath.Ext(d.Name()) == ".sql" {
			hasMigrations = true
		}

		return nil
	})

	if err != nil {
		return fail(entry, err)
	}

	if !hasMigrations {
		entry.Status = "no_change"
		entry.CompletedAt = stamp()

		fmt.Printf("Skipping %s: no migration files found in %s\n", step.Name, step.Path)

		return entry, nil
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{MigrationsTable: migrationsTable})
	if err != nil {
		return fail(entry, err)
	}

	m, err := migrate.NewWithDatabaseInstance("file://"+step.Path, step.Name, driver)
	if err != nil {
		return fail(entry, err)
	}

	if before, dirty, verErr := m.Version(); verErr == nil {
		entry.VersionBefore = &before
		if dirty {
			return fail(entry, fmt.Errorf(
				"%s (%s) is dirty at version %d — run `migrate force <version>` manually before the pipeline can proceed; the ordered run has stopped here so no dependent step runs against an inconsistent schema",
				step.Name, migrationsTable, before,
			))
		}
	} else if !errors.Is(verErr, migrate.ErrNilVersion) {
		return fail(entry, verErr)
	}

	fmt.Printf("Running %s migrations for %s (%s, tracked in %s)\n", direction, step.Name, step.Path, migrationsTable)

	if direction == "down" {
		n, convErr := strconv.Atoi(stepsBackRaw)
		if convErr != nil || n <= 0 {
			n = 1
		}
		err = m.Steps(-n)
	} else {
		err = m.Up()
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fail(entry, err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		entry.Status = "no_change"
	} else {
		entry.Status = "applied"
	}

	if after, _, verErr := m.Version(); verErr == nil {
		entry.VersionAfter = &after
	} else if errors.Is(verErr, migrate.ErrNilVersion) {
		var zero uint
		entry.VersionAfter = &zero
	}

	entry.CompletedAt = stamp()
	return entry, nil
}

// acquirePipelineLock takes a Postgres session-level advisory lock on the
// shared database, held for the ENTIRE ordered run rather than per step.
// This stops two pipeline runs (e.g. a retry and a manual dispatch) from
// interleaving steps against each other, which is the actual source of
// "data conflict" when order matters: a second run could otherwise start
// applying `common` while the first run is midway through a dependent
// service, even though both target the same database.
func acquirePipelineLock(db *sql.DB) (func(), error) {
	if _, err := db.Exec("SELECT pg_advisory_lock($1)", pipelineLockKey); err != nil {
		return nil, err
	}
	return func() {
		if _, err := db.Exec("SELECT pg_advisory_unlock($1)", pipelineLockKey); err != nil {
			fmt.Printf("warning: failed to release pipeline lock: %v\n", err)
		}
	}, nil
}

func loadWorkflow() (Workflow, error) {
	data, err := os.ReadFile(workflowFile)
	if err != nil {
		return Workflow{}, err
	}

	var workflow Workflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		return Workflow{}, err
	}

	for _, s := range workflow.Migration.Steps {
		if s.Name == "" || s.Path == "" {
			return Workflow{}, fmt.Errorf("invalid step in %s: name and path are required (got name=%q path=%q)", workflowFile, s.Name, s.Path)
		}
	}

	return workflow, nil
}

func reverseSteps(steps []Step) []Step {
	reversed := make([]Step, len(steps))
	for i, s := range steps {
		reversed[len(steps)-1-i] = s
	}
	return reversed
}

// flushChangelog writes this run's entries to migrations/history/runs/<run_id>.json
// (a complete, standalone record of the run) and merges them into the
// cumulative migrations/history/changelog.json. Both are plain JSON arrays.
func flushChangelog(runID string, entries []ChangelogEntry) error {
	if err := os.MkdirAll(filepath.Join(historyDir, "runs"), 0o755); err != nil {
		return err
	}

	runData, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(historyDir, "runs", runID+".json"), runData, 0o644); err != nil {
		return err
	}

	var master []ChangelogEntry
	if existing, readErr := os.ReadFile(changelogFile); readErr == nil {
		_ = json.Unmarshal(existing, &master)
	}
	master = replaceRunEntries(master, runID, entries)

	masterData, err := json.MarshalIndent(master, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(changelogFile, masterData, 0o644)
}

// replaceRunEntries drops any previously-flushed entries for this run before
// appending the current set, so flushing after every step never produces
// duplicate rows in the cumulative changelog.
func replaceRunEntries(master []ChangelogEntry, runID string, entries []ChangelogEntry) []ChangelogEntry {
	filtered := master[:0]
	for _, e := range master {
		if e.RunID != runID {
			filtered = append(filtered, e)
		}
	}
	return append(filtered, entries...)
}

func fail(entry ChangelogEntry, err error) (ChangelogEntry, error) {
	entry.Status = "failed"
	entry.Error = err.Error()
	entry.CompletedAt = stamp()
	return entry, err
}

func stamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
