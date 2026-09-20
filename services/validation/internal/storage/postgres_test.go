//go:build integration

// Needs a live Postgres: docker compose up -d postgres

package storage

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	shareddb "github.com/medapati-cloud/medapati-cloud/pkg/database"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// testDSN mirrors docker-compose.yml, overridable via DB_URL.
func testDSN() string {
	if dsn := os.Getenv("DB_URL"); dsn != "" {
		return dsn
	}
	return "postgres://medapati123DB:medapati_cloud@localhost:5432/medapati_cloud?sslmode=disable"
}

// newTestStore returns a store backed by the real database, plus the raw handle.
func newTestStore(t *testing.T) (*PostgresStore, *sql.DB) {
	t.Helper()

	db, err := shareddb.Connect(shareddb.Config{
		DSN:        testDSN(),
		SchemaName: "validation_service",
	})
	if err != nil {
		t.Fatalf("cannot reach PostgreSQL at %s: %v\n"+
			"These are integration tests -- start it with: docker compose up -d postgres",
			testDSN(), err)
	}

	store, err := NewPostgresStore(db)
	if err != nil {
		t.Fatalf("NewPostgresStore failed: %v (run Validation migrations before integration tests)", err)
	}

	return store, db
}

// runPrefix keeps each run isolated from previous runs and from real data.
func runPrefix(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("test-%d-%s", time.Now().UnixNano(), t.Name())
}

// cleanup removes only the rows this test created.
func cleanup(t *testing.T, db *sql.DB, prefix string) {
	t.Helper()
	if _, err := db.Exec(
		`DELETE FROM validation_service.validations WHERE trace_id LIKE $1`,
		prefix+"%",
	); err != nil {
		t.Logf("cleanup failed for prefix %s: %v", prefix, err)
	}
}

func sampleValidation(prefix, suffix string, status models.ValidationStatus, at time.Time) *models.Validation {
	return &models.Validation{
		TraceID:     prefix + "-" + suffix,
		RecoveryID:  prefix + "-rec",
		IncidentID:  prefix + "-inc",
		ServiceName: "payment-service",
		Status:      status,
		Checks: []models.CheckResult{
			{Name: "recovery-acknowledged", Passed: true, Message: "recovery event received with a recovery ID"},
			{Name: "recovery-outcome", Passed: status == models.StatusPassed, Message: "reported outcome"},
		},
		Message:     "stored by the storage integration suite",
		ValidatedAt: at.UTC(),
		InitiatedBy: "storage-test",
		RequestID:   prefix + "-req",
	}
}

func TestPostgres_SaveAndGet_RoundTrip(t *testing.T) {
	store, db := newTestStore(t)
	prefix := runPrefix(t)
	defer cleanup(t, db, prefix)

	want := sampleValidation(prefix, "a", models.StatusFailed, time.Now())

	if err := store.Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, ok := store.Get(want.TraceID)
	if !ok {
		t.Fatalf("Get(%s) reported not found immediately after Save", want.TraceID)
	}

	if got.RecoveryID != want.RecoveryID ||
		got.IncidentID != want.IncidentID ||
		got.ServiceName != want.ServiceName ||
		got.Status != want.Status ||
		got.Message != want.Message ||
		got.InitiatedBy != want.InitiatedBy ||
		got.RequestID != want.RequestID {
		t.Errorf("scalar fields did not survive the round trip:\n got  %+v\n want %+v", got, want)
	}

	// Postgres stores microseconds, so compare at millisecond tolerance.
	if diff := got.ValidatedAt.Sub(want.ValidatedAt); diff > time.Millisecond || diff < -time.Millisecond {
		t.Errorf("ValidatedAt drifted by %v: got %v, want %v", diff, got.ValidatedAt, want.ValidatedAt)
	}
}

func TestPostgres_ChecksJSONB_RoundTrip(t *testing.T) {
	store, db := newTestStore(t)
	prefix := runPrefix(t)
	defer cleanup(t, db, prefix)

	want := sampleValidation(prefix, "checks", models.StatusFailed, time.Now())

	if err := store.Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, ok := store.Get(want.TraceID)
	if !ok {
		t.Fatal("record not found")
	}

	if len(got.Checks) != len(want.Checks) {
		t.Fatalf("expected %d checks, got %d", len(want.Checks), len(got.Checks))
	}
	for i := range want.Checks {
		if got.Checks[i] != want.Checks[i] {
			t.Errorf("check %d changed: got %+v, want %+v", i, got.Checks[i], want.Checks[i])
		}
	}
}

func TestPostgres_EmptyChecks_IsNotNullOnRead(t *testing.T) {
	store, db := newTestStore(t)
	prefix := runPrefix(t)
	defer cleanup(t, db, prefix)

	v := sampleValidation(prefix, "empty", models.StatusFailed, time.Now())
	v.Checks = []models.CheckResult{}

	if err := store.Save(v); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, ok := store.Get(v.TraceID)
	if !ok {
		t.Fatal("record not found")
	}
	if got.Checks == nil {
		t.Error("Checks came back nil; an empty check list must stay an empty slice, " +
			"otherwise consumers cannot tell 'no checks ran' from 'field missing'")
	}
	if len(got.Checks) != 0 {
		t.Errorf("expected 0 checks, got %d", len(got.Checks))
	}
}

func TestPostgres_Save_UpsertsRatherThanDuplicating(t *testing.T) {
	store, db := newTestStore(t)
	prefix := runPrefix(t)
	defer cleanup(t, db, prefix)

	v := sampleValidation(prefix, "upsert", models.StatusInProgress, time.Now())
	v.IncidentID = ""
	v.ServiceName = ""
	if err := store.Save(v); err != nil {
		t.Fatalf("first Save: %v", err)
	}

	// Completion must replace the progress record and fill in later payload fields.
	v.Status = models.StatusPassed
	v.IncidentID = prefix + "-inc"
	v.ServiceName = "payments"
	v.Message = "re-validated and now passing"
	if err := store.Save(v); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	var count int
	if err := db.QueryRow(
		`SELECT count(*) FROM validation_service.validations WHERE trace_id = $1`,
		v.TraceID,
	).Scan(&count); err != nil {
		t.Fatalf("count query: %v", err)
	}
	if count != 1 {
		t.Errorf("expected exactly 1 row after re-saving the same validation ID, got %d", count)
	}

	got, ok := store.Get(v.TraceID)
	if !ok {
		t.Fatal("record not found after upsert")
	}
	if got.Status != models.StatusPassed {
		t.Errorf("upsert did not update status: got %q, want %q", got.Status, models.StatusPassed)
	}
	if got.Message != "re-validated and now passing" {
		t.Errorf("upsert did not update message: got %q", got.Message)
	}
	if got.IncidentID != v.IncidentID || got.ServiceName != v.ServiceName {
		t.Errorf("upsert did not update completion fields: got incident=%q service=%q", got.IncidentID, got.ServiceName)
	}
}

// GetByRecoveryID must return the newest validation; this is what the index serves.
func TestPostgres_GetByRecoveryID_ReturnsNewest(t *testing.T) {
	store, db := newTestStore(t)
	prefix := runPrefix(t)
	defer cleanup(t, db, prefix)

	base := time.Now().Add(-time.Hour)

	older := sampleValidation(prefix, "older", models.StatusFailed, base)
	newer := sampleValidation(prefix, "newer", models.StatusPassed, base.Add(30*time.Minute))
	// Both share the same RecoveryID by construction.

	if err := store.Save(older); err != nil {
		t.Fatalf("Save older: %v", err)
	}
	if err := store.Save(newer); err != nil {
		t.Fatalf("Save newer: %v", err)
	}

	got, ok := store.GetByRecoveryID(older.RecoveryID)
	if !ok {
		t.Fatalf("GetByRecoveryID(%s) reported not found", older.RecoveryID)
	}
	if got.TraceID != newer.TraceID {
		t.Errorf("expected the newest validation %s, got %s -- a stale verdict here would tell "+
			"the rest of the platform a recovery failed when it has since been re-validated",
			newer.TraceID, got.TraceID)
	}
}

func TestPostgres_GetByRecoveryID_UnknownIsNotFound(t *testing.T) {
	store, _ := newTestStore(t)

	if v, ok := store.GetByRecoveryID("rec-does-not-exist-" + runPrefix(t)); ok {
		t.Errorf("expected not found, got %+v", v)
	}
}

func TestPostgres_Get_UnknownIsNotFound(t *testing.T) {
	store, _ := newTestStore(t)

	if v, ok := store.Get("val-does-not-exist-" + runPrefix(t)); ok {
		t.Errorf("expected not found, got %+v", v)
	}
}

func TestPostgres_GetAll_IsNewestFirst(t *testing.T) {
	store, db := newTestStore(t)
	prefix := runPrefix(t)
	defer cleanup(t, db, prefix)

	base := time.Now().Add(-2 * time.Hour)
	oldest := sampleValidation(prefix, "1-oldest", models.StatusFailed, base)
	middle := sampleValidation(prefix, "2-middle", models.StatusFailed, base.Add(time.Minute))
	newest := sampleValidation(prefix, "3-newest", models.StatusPassed, base.Add(2*time.Minute))

	for _, v := range []*models.Validation{middle, oldest, newest} { // deliberately out of order
		if err := store.Save(v); err != nil {
			t.Fatalf("Save %s: %v", v.TraceID, err)
		}
	}

	all := store.GetAll()
	if all == nil {
		t.Fatal("GetAll returned nil; it must return an empty slice rather than nil")
	}

	// Other rows may exist, so check the relative order of ours only.
	var seen []string
	for _, v := range all {
		switch v.TraceID {
		case oldest.TraceID, middle.TraceID, newest.TraceID:
			seen = append(seen, v.TraceID)
		}
	}

	want := []string{newest.TraceID, middle.TraceID, oldest.TraceID}
	if len(seen) != len(want) {
		t.Fatalf("expected to find %d of our records, found %d", len(want), len(seen))
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("GetAll is not newest-first: position %d is %s, expected %s", i, seen[i], want[i])
		}
	}
}

// Constructing a store twice against a migrated schema must be harmless.
func TestPostgres_NewPostgresStore_IsIdempotent(t *testing.T) {
	_, db := newTestStore(t)

	if _, err := NewPostgresStore(db); err != nil {
		t.Fatalf("second NewPostgresStore failed -- startup is not idempotent: %v", err)
	}
}

// Without its index the by-recovery lookup degrades to a sequential scan.
func TestPostgres_RecoveryIDIndexExists(t *testing.T) {
	_, db := newTestStore(t)

	var count int
	err := db.QueryRow(`
		SELECT count(*) FROM pg_indexes
		WHERE schemaname = 'validation_service'
		  AND tablename  = 'validations'
		  AND indexname  = 'idx_validations_recovery_id_validated_at'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("pg_indexes query: %v", err)
	}
	if count != 1 {
		t.Error("idx_validations_recovery_id_validated_at is missing -- GetByRecoveryID " +
			"will fall back to a sequential scan")
	}
}
