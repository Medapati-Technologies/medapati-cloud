package storage

import (
	"database/sql"
	"encoding/json"

	"medapati-cloud/internal/models"
)

// Per the shared contracts reference (section 8): table names are always
// plural, lowercase, snake_case. validation-service owns "validations".
const createTableSQL = `
CREATE TABLE IF NOT EXISTS validations (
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
		INSERT INTO validations (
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
		FROM validations WHERE validation_id = $1`, id)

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
		FROM validations ORDER BY validated_at DESC`)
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
		FROM validations WHERE recovery_id = $1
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

	json.Unmarshal(checksJSON, &v.Checks)
	return &v, nil
}
