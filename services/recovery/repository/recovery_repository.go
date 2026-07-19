package repository

import (
	"database/sql"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/models"
)
type RecoveryRepository struct {
	DB *sql.DB
}

func NewRecoveryRepository(db *sql.DB) *RecoveryRepository {
	return &RecoveryRepository{DB: db}
}

func (r *RecoveryRepository) CreateRecovery(rec models.Recovery) error {
	query := `INSERT INTO recoveries
		(recovery_id, incident_id, correlation_id, service_name, strategy, status, started_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.DB.Exec(query, rec.RecoveryID, rec.IncidentID, rec.CorrelationID,
		rec.ServiceName, rec.Strategy, rec.Status, rec.StartedAt)
	return err
}

func (r *RecoveryRepository) UpdateStatus(recoveryID, status string) error {
	query := `UPDATE recoveries SET status = $1, completed_at = $2 WHERE recovery_id = $3`
	var completedAt interface{}
	if status == "completed" || status == "failed" {
		completedAt = time.Now().UTC()
	} else {
		completedAt = nil
	}
	_, err := r.DB.Exec(query, status, completedAt, recoveryID)
	return err
}

func (r *RecoveryRepository) GetByID(recoveryID string) (models.Recovery, error) {
	var rec models.Recovery
	query := `SELECT recovery_id, incident_id, correlation_id, service_name, strategy, status, started_at, completed_at
		FROM recoveries WHERE recovery_id = $1`
	err := r.DB.QueryRow(query, recoveryID).Scan(&rec.RecoveryID, &rec.IncidentID,
		&rec.CorrelationID, &rec.ServiceName, &rec.Strategy, &rec.Status, &rec.StartedAt, &rec.CompletedAt)
	return rec, err
}

func (r *RecoveryRepository) GetHistory() ([]models.Recovery, error) {
	rows, err := r.DB.Query(`SELECT recovery_id, incident_id, correlation_id, service_name, strategy, status, started_at, completed_at FROM recoveries ORDER BY started_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.Recovery
	for rows.Next() {
		var rec models.Recovery
		rows.Scan(&rec.RecoveryID, &rec.IncidentID, &rec.CorrelationID,
			&rec.ServiceName, &rec.Strategy, &rec.Status, &rec.StartedAt, &rec.CompletedAt)
		results = append(results, rec)
	}
	return results, nil
}