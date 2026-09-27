package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, fmt.Errorf("validation database is required")
	}
	// Schema changes belong to the versioned migrations, not service startup.
	// This checks both the base table and the checks column from version 2.
	if _, err := db.Exec(`SELECT trace_id, checks FROM validation_service.validations LIMIT 0`); err != nil {
		return nil, fmt.Errorf("validation schema is missing or outdated; run services/validation/migrations: %w", err)
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Save(v *models.Validation) error {
	checksJSON, _ := json.Marshal(v.Checks)

	// trace_id is the primary key, so a second validation under the same trace
	// overwrites the first. That is only safe if one trace yields exactly one
	// recovery. Log it rather than let a result disappear silently.
	if existing, found := s.Get(v.TraceID); found && existing.RecoveryID != v.RecoveryID {
		log.Printf("trace %s already has a validation for recovery %s; overwriting with recovery %s",
			v.TraceID, existing.RecoveryID, v.RecoveryID)
	}

	_, err := s.db.Exec(`
		INSERT INTO validation_service.validations (
			trace_id, recovery_id, incident_id, service_name, status,
			checks, message, validated_at, initiated_by, request_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (trace_id) DO UPDATE SET
			recovery_id = EXCLUDED.recovery_id,
			incident_id = EXCLUDED.incident_id,
			service_name = EXCLUDED.service_name,
			status = EXCLUDED.status,
			checks = EXCLUDED.checks,
			message = EXCLUDED.message,
			validated_at = EXCLUDED.validated_at,
			initiated_by = EXCLUDED.initiated_by,
			request_id = EXCLUDED.request_id
	`,
		v.TraceID, v.RecoveryID, v.IncidentID, v.ServiceName, v.Status,
		checksJSON, v.Message, v.ValidatedAt, v.InitiatedBy, v.RequestID,
	)
	return err
}

func (s *PostgresStore) Get(traceID string) (*models.Validation, bool) {
	row := s.db.QueryRow(`SELECT
		trace_id, recovery_id, incident_id, service_name, status,
		checks, message, validated_at, initiated_by, request_id
		FROM validation_service.validations WHERE trace_id = $1`, traceID)

	v, err := scanValidation(row)
	if err != nil {
		return nil, false
	}
	return v, true
}

func (s *PostgresStore) GetAll() []*models.Validation {
	rows, err := s.db.Query(`SELECT
		trace_id, recovery_id, incident_id, service_name, status,
		checks, message, validated_at, initiated_by, request_id
		FROM validation_service.validations ORDER BY validated_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	result := make([]*models.Validation, 0)
	for rows.Next() {
		v, err := scanValidation(rows)
		if err != nil {
			continue
		}
		result = append(result, v)
	}
	return result
}

func (s *PostgresStore) GetByRecoveryID(recoveryID string) (*models.Validation, bool) {
	row := s.db.QueryRow(`SELECT
		trace_id, recovery_id, incident_id, service_name, status,
		checks, message, validated_at, initiated_by, request_id
		FROM validation_service.validations WHERE recovery_id = $1
		ORDER BY validated_at DESC LIMIT 1`, recoveryID)

	v, err := scanValidation(row)
	if err != nil {
		return nil, false
	}
	return v, true
}

// scanRow abstracts over *sql.Row and *sql.Rows
type scanRow interface {
	Scan(dest ...interface{}) error
}

func scanValidation(row scanRow) (*models.Validation, error) {
	var v models.Validation
	var checksJSON []byte

	err := row.Scan(
		&v.TraceID, &v.RecoveryID, &v.IncidentID, &v.ServiceName, &v.Status,
		&checksJSON, &v.Message, &v.ValidatedAt, &v.InitiatedBy, &v.RequestID,
	)
	if err != nil {
		return nil, err
	}

	// A corrupt checks column is logged, not silently treated as "no checks ran".
	if len(checksJSON) > 0 {
		if err := json.Unmarshal(checksJSON, &v.Checks); err != nil {
			log.Printf("validation %s: could not decode checks column: %v", v.TraceID, err)
		}
	}
	return &v, nil
}
