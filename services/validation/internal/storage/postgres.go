package storage

import (
	"database/sql"
	"encoding/json"
	"log"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// Queries are schema-qualified: *sql.DB is a pool, so search_path is unreliable.
const createTableSQL = `
CREATE SCHEMA IF NOT EXISTS validation_service;

CREATE TABLE IF NOT EXISTS validation_service.validations (
	validation_id   TEXT PRIMARY KEY,
	recovery_id     TEXT NOT NULL,
	incident_id     TEXT NOT NULL,
	service_name    TEXT NOT NULL,
	status          TEXT NOT NULL,
	checks          JSONB,
	message         TEXT,
	validated_at    TIMESTAMPTZ NOT NULL,
	initiated_by    TEXT,
	request_id      TEXT
);

-- GetByRecoveryID is the hot lookup: other services and the UI know the
-- recovery ID, not the validation ID. It filters on recovery_id and takes
-- the newest row, so the index is composite in that order -- Postgres can
-- then satisfy both the filter and the ORDER BY ... LIMIT 1 from the index
-- instead of scanning the table.
CREATE INDEX IF NOT EXISTS idx_validations_recovery_id_validated_at
	ON validation_service.validations (recovery_id, validated_at DESC);
`

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if _, err := db.Exec(createTableSQL); err != nil {
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Save(v *models.Validation) error {
	checksJSON, _ := json.Marshal(v.Checks)

	_, err := s.db.Exec(`
		INSERT INTO validation_service.validations (
			validation_id, recovery_id, incident_id, service_name, status,
			checks, message, validated_at, initiated_by, request_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (validation_id) DO UPDATE SET
			status = EXCLUDED.status,
			checks = EXCLUDED.checks,
			message = EXCLUDED.message,
			validated_at = EXCLUDED.validated_at
	`,
		v.ValidationID, v.RecoveryID, v.IncidentID, v.ServiceName, v.Status,
		checksJSON, v.Message, v.ValidatedAt, v.InitiatedBy, v.RequestID,
	)
	return err
}

func (s *PostgresStore) Get(id string) (*models.Validation, bool) {
	row := s.db.QueryRow(`SELECT
		validation_id, recovery_id, incident_id, service_name, status,
		checks, message, validated_at, initiated_by, request_id
		FROM validation_service.validations WHERE validation_id = $1`, id)

	v, err := scanValidation(row)
	if err != nil {
		return nil, false
	}
	return v, true
}

func (s *PostgresStore) GetAll() []*models.Validation {
	rows, err := s.db.Query(`SELECT
		validation_id, recovery_id, incident_id, service_name, status,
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
		validation_id, recovery_id, incident_id, service_name, status,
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
		&v.ValidationID, &v.RecoveryID, &v.IncidentID, &v.ServiceName, &v.Status,
		&checksJSON, &v.Message, &v.ValidatedAt, &v.InitiatedBy, &v.RequestID,
	)
	if err != nil {
		return nil, err
	}

	// A corrupt checks column is logged, not silently treated as "no checks ran".
	if len(checksJSON) > 0 {
		if err := json.Unmarshal(checksJSON, &v.Checks); err != nil {
			log.Printf("⚠️ validation %s: could not decode checks column: %v", v.ValidationID, err)
		}
	}
	return &v, nil
}
