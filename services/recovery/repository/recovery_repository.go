package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

type RecoveryRepository struct {
	db *sql.DB
}

func NewRecoveryRepository(db *sql.DB) *RecoveryRepository {
	return &RecoveryRepository{db: db}
}

func (r *RecoveryRepository) EnsureSchema() error {
	if r == nil || r.db == nil {
		return fmt.Errorf("recovery repository database is required")
	}
	return nil
}

// VerifySchema accepts fresh schema-created databases as valid and only fails
// when the required Recovery tables are still missing. The schema bootstrap is
// managed by the project SQL init files and migration scripts, not by embedding
// a second duplicate schema definition in Go code.
func (r *RecoveryRepository) VerifySchema() error {
	if r == nil || r.db == nil {
		return fmt.Errorf("recovery repository database is required")
	}
	if err := r.EnsureSchema(); err != nil {
		return err
	}

	if _, err := r.db.Exec(`SELECT recovery_id, target FROM recovery_service.recoveries LIMIT 0`); err != nil {
		return fmt.Errorf("recovery schema is missing; run services/recovery/migrations: %w", err)
	}
	if _, err := r.db.Exec(`SELECT recovery_id, description, statement, updated_at FROM recovery_service.recovery_steps LIMIT 0`); err != nil {
		return fmt.Errorf("recovery step schema is missing or outdated; run services/recovery/migrations: %w", err)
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

// Create inserts a new recovery execution together with its pending
// steps, in one transaction.
//
// The workflow + incident combination is unique so that duplicate
// workflow events do not create duplicate recovery executions. It
// returns false when the recovery already exists.
func (r *RecoveryRepository) Create(recovery *models.Recovery, steps []string) (bool, error) {
	if recovery == nil {
		return false, fmt.Errorf("recovery is required")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return false, fmt.Errorf("begin recovery transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO recovery_service.recoveries (
			recovery_id, workflow_id, incident_id, service_name, trace_id, correlation_id,
			action, target, status, attempt, started_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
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

	// Duplicate workflow + incident: nothing inserted.
	if rows == 0 {
		return false, nil
	}

	now := time.Now().UTC()

	for i, description := range steps {
		if _, err := tx.Exec(`
			INSERT INTO recovery_service.recovery_steps (
				recovery_id, step_number, description, status, statement, updated_at
			)
			VALUES ($1, $2, $3, $4, '', $5)
		`,
			recovery.RecoveryID,
			i+1,
			description,
			models.StepStatusPending,
			now,
		); err != nil {
			return false, fmt.Errorf("insert recovery step %d: %w", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit recovery: %w", err)
	}

	return true, nil
}

// Complete updates the final recovery status.
func (r *RecoveryRepository) Complete(recovery *models.Recovery) error {
	if recovery == nil {
		return fmt.Errorf("recovery is required")
	}

	result, err := r.db.Exec(`
		UPDATE recovery_service.recoveries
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
		 FROM recovery_service.recoveries
		 WHERE recovery_id = $1`,
		id,
	)

	return scanRecovery(row)
}

func (r *RecoveryRepository) GetHistory() ([]*models.Recovery, error) {
	rows, err := r.db.Query(
		`SELECT ` + selectColumns + `
		 FROM recovery_service.recoveries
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

const selectStepColumns = `
	recovery_id,
	step_number,
	description,
	status,
	statement,
	executed_at,
	updated_at
`

// UpdateStep records a step's new status and, once the step has been
// executed, the confirmation statement generated for it.
func (r *RecoveryRepository) UpdateStep(
	recoveryID string,
	stepNumber int,
	status string,
	statement string,
) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("recovery repository database is required")
	}

	now := time.Now().UTC()

	var executedAt *time.Time
	if status == models.StepStatusCompleted || status == models.StepStatusFailed {
		executedAt = &now
	}

	result, err := r.db.Exec(`
		UPDATE recovery_service.recovery_steps
		SET status = $1, statement = $2, executed_at = $3, updated_at = $4
		WHERE recovery_id = $5 AND step_number = $6
	`,
		status,
		statement,
		executedAt,
		now,
		recoveryID,
		stepNumber,
	)
	if err != nil {
		return fmt.Errorf("update recovery step %d: %w", stepNumber, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get updated step rows: %w", err)
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetSteps returns every step recorded for a recovery, in step order.
func (r *RecoveryRepository) GetSteps(recoveryID string) ([]*models.RecoveryStep, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("recovery repository database is required")
	}

	rows, err := r.db.Query(
		`SELECT `+selectStepColumns+`
		 FROM recovery_service.recovery_steps
		 WHERE recovery_id = $1
		 ORDER BY step_number ASC`,
		recoveryID,
	)
	if err != nil {
		return nil, fmt.Errorf("query recovery steps: %w", err)
	}
	defer rows.Close()

	steps := make([]*models.RecoveryStep, 0)

	for rows.Next() {
		step := &models.RecoveryStep{}

		if err := rows.Scan(
			&step.RecoveryID,
			&step.StepNumber,
			&step.Description,
			&step.Status,
			&step.Statement,
			&step.ExecutedAt,
			&step.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan recovery step: %w", err)
		}

		steps = append(steps, step)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read recovery steps: %w", err)
	}

	return steps, nil
}

// GetLatestRecoveryID returns the most recently started recovery, used
// when the status API is called without a specific recoveryId.
func (r *RecoveryRepository) GetLatestRecoveryID() (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("recovery repository database is required")
	}

	var recoveryID string

	err := r.db.QueryRow(
		`SELECT recovery_id FROM recovery_service.recoveries ORDER BY started_at DESC LIMIT 1`,
	).Scan(&recoveryID)

	if err != nil {
		return "", err
	}

	return recoveryID, nil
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
