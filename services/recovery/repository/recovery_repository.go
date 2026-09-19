package repository

import (
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

//go:embed schema.sql
var schemaSQL string

type RecoveryRepository struct {
	db *sql.DB
}

func NewRecoveryRepository(db *sql.DB) *RecoveryRepository {
	return &RecoveryRepository{db: db}
}

// EnsureSchema creates the Recovery Service tables and indexes.
func (r *RecoveryRepository) EnsureSchema() error {
	if r == nil || r.db == nil {
		return fmt.Errorf("recovery repository database is required")
	}

	if _, err := r.db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("apply recovery schema: %w", err)
	}

	return nil
}

const selectColumns = `
	recovery_id,
	workflow_id,
	incident_id,
	service_name,
	trace_id,
	correlation_id,
	action,
	target,
	status,
	attempt,
	started_at,
	completed_at,
	error
`

// Create inserts a new recovery execution.
//
// The workflow + incident combination is unique so that duplicate
// workflow events do not create duplicate recovery executions.
func (r *RecoveryRepository) Create(recovery *models.Recovery) (bool, error) {
	if recovery == nil {
		return false, fmt.Errorf("recovery is required")
	}

	result, err := r.db.Exec(`
		INSERT INTO recoveries (
			recovery_id,
			workflow_id,
			incident_id,
			service_name,
			trace_id,
			correlation_id,
			action,
			target,
			status,
			attempt,
			started_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11
		)
		ON CONFLICT (workflow_id, incident_id) DO NOTHING
	`,
		recovery.RecoveryID,
		recovery.WorkflowID,
		recovery.IncidentID,
		recovery.ServiceName,
		recovery.TraceID,
		recovery.CorrelationID,
		recovery.Action,
		recovery.Target,
		recovery.Status,
		recovery.Attempt,
		recovery.StartedAt,
	)

	if err != nil {
		return false, fmt.Errorf("insert recovery: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get inserted rows: %w", err)
	}

	return rows > 0, nil
}

// Complete updates the final recovery status.
func (r *RecoveryRepository) Complete(recovery *models.Recovery) error {
	if recovery == nil {
		return fmt.Errorf("recovery is required")
	}

	result, err := r.db.Exec(`
		UPDATE recoveries
		SET
			status = $1,
			attempt = $2,
			completed_at = $3,
			error = $4
		WHERE recovery_id = $5
	`,
		recovery.Status,
		recovery.Attempt,
		recovery.CompletedAt,
		recovery.Error,
		recovery.RecoveryID,
	)

	if err != nil {
		return fmt.Errorf("update recovery: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get updated rows: %w", err)
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *RecoveryRepository) GetByID(id string) (*models.Recovery, error) {
	row := r.db.QueryRow(
		`SELECT `+selectColumns+`
		 FROM recoveries
		 WHERE recovery_id = $1`,
		id,
	)

	return scanRecovery(row)
}

func (r *RecoveryRepository) GetHistory() ([]*models.Recovery, error) {
	rows, err := r.db.Query(
		`SELECT ` + selectColumns + `
		 FROM recoveries
		 ORDER BY started_at DESC`,
	)

	if err != nil {
		return nil, fmt.Errorf("query recovery history: %w", err)
	}

	defer rows.Close()

	recoveries := make([]*models.Recovery, 0)

	for rows.Next() {
		recovery, err := scanRecovery(rows)
		if err != nil {
			return nil, err
		}

		recoveries = append(recoveries, recovery)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read recovery history: %w", err)
	}

	return recoveries, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRecovery(s scanner) (*models.Recovery, error) {
	recovery := &models.Recovery{}

	var recoveryError sql.NullString

	err := s.Scan(
		&recovery.RecoveryID,
		&recovery.WorkflowID,
		&recovery.IncidentID,
		&recovery.ServiceName,
		&recovery.TraceID,
		&recovery.CorrelationID,
		&recovery.Action,
		&recovery.Target,
		&recovery.Status,
		&recovery.Attempt,
		&recovery.StartedAt,
		&recovery.CompletedAt,
		&recoveryError,
	)

	if err != nil {
		return nil, err
	}

	if recoveryError.Valid {
		recovery.Error = recoveryError.String
	}

	return recovery, nil
}