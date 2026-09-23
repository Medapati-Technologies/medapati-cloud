package repository

import (
	"database/sql"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/models"
)

type IncidentRepository struct {
	db *sql.DB
}

func NewIncidentRepository(db *sql.DB) *IncidentRepository {
	return &IncidentRepository{db: db}
}

// CreateIncident saves a new incident to the database
func (r *IncidentRepository) CreateIncident(inc *models.Incident) error {
	query := `INSERT INTO incidents
		(id, severity, status, source, title, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(query,
		inc.ID, inc.Severity, inc.Status,
		inc.Source, inc.Title, inc.Description,
		inc.CreatedAt, inc.UpdatedAt)
	return err
}

// GetIncident retrieves a single incident by its ID
func (r *IncidentRepository) GetIncident(id string) (*models.Incident, error) {
	inc := &models.Incident{}
	query := `SELECT id, severity, status, source, title,
		description, created_at, updated_at
		FROM incidents WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&inc.ID, &inc.Severity, &inc.Status,
		&inc.Source, &inc.Title, &inc.Description,
		&inc.CreatedAt, &inc.UpdatedAt)
	return inc, err
}

// GetAllIncidents retrieves every incident from the database
func (r *IncidentRepository) GetAllIncidents() ([]*models.Incident, error) {
	rows, err := r.db.Query(`SELECT id, severity, status, source,
		title, description, created_at, updated_at FROM incidents`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var incidents []*models.Incident
	for rows.Next() {
		inc := &models.Incident{}
		rows.Scan(&inc.ID, &inc.Severity, &inc.Status,
			&inc.Source, &inc.Title, &inc.Description,
			&inc.CreatedAt, &inc.UpdatedAt)
		incidents = append(incidents, inc)
	}
	return incidents, nil
}

// UpdateIncidentStatus changes the status of an existing incident
func (r *IncidentRepository) UpdateIncidentStatus(id, status string) error {
	query := `UPDATE incidents SET status=$1, updated_at=$2 WHERE id=$3`
	_, err := r.db.Exec(query, status, time.Now(), id)
	return err
}
