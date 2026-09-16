package repository

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)

type RecoveryRepository struct {
	db *sql.DB
}

func NewRecoveryRepository(db *sql.DB) *RecoveryRepository {
	return &RecoveryRepository{
		db: db,
	}
}

func (r *RecoveryRepository) Create(
	recovery *models.Recovery,
) error {

	_, err := r.db.Exec(`
		INSERT INTO recoveries (
			recovery_id,
			workflow_id,
			incident_id,
			status,
			started_at
		)
		VALUES ($1, $2, $3, $4, $5)
	`,
		recovery.RecoveryID,
		recovery.WorkflowID,
		recovery.IncidentID,
		recovery.Status,
		recovery.StartedAt,
	)

	return err
}

func (r *RecoveryRepository) Complete(
	recovery *models.Recovery,
) error {

	_, err := r.db.Exec(`
		UPDATE recoveries
		SET
			status = $1,
			completed_at = $2,
			error = $3
		WHERE recovery_id = $4
	`,
		recovery.Status,
		recovery.CompletedAt,
		recovery.Error,
		recovery.RecoveryID,
	)

	return err
}

func (r *RecoveryRepository) GetByID(
	id string,
) (*models.Recovery, error) {

	recovery := &models.Recovery{}
	var recoveryError sql.NullString

	err := r.db.QueryRow(`
		SELECT
			recovery_id,
			workflow_id,
			incident_id,
			status,
			started_at,
			completed_at,
			error
		FROM recoveries
		WHERE recovery_id = $1
	`, id).Scan(
		&recovery.RecoveryID,
		&recovery.WorkflowID,
		&recovery.IncidentID,
		&recovery.Status,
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

func (r *RecoveryRepository) GetHistory() ([]*models.Recovery, error) {
	rows, err := r.db.Query(`
		SELECT
			recovery_id,
			workflow_id,
			incident_id,
			status,
			started_at,
			completed_at,
			error
		FROM recoveries
		ORDER BY started_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recoveries []*models.Recovery
	for rows.Next() {
		recovery := &models.Recovery{}
		var recoveryError sql.NullString

		if err := rows.Scan(
			&recovery.RecoveryID,
			&recovery.WorkflowID,
			&recovery.IncidentID,
			&recovery.Status,
			&recovery.StartedAt,
			&recovery.CompletedAt,
			&recoveryError,
		); err != nil {
			return nil, err
		}
		if recoveryError.Valid {
			recovery.Error = recoveryError.String
		}
		recoveries = append(recoveries, recovery)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return recoveries, nil
}
