package repository

import (
	"context"
	"database/sql"

	"impact/internal/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SaveIncident(ctx context.Context, incident models.Incident) error {
	query := `INSERT INTO incidents(incident_id, business_impact, services_affected, users_affected, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (incident_id) DO NOTHING`
	_, err := r.db.ExecContext(ctx, query,
		incident.IncidentID,
		incident.BusinessImpact,
		incident.ServicesAffected,
		incident.UsersAffected,
		incident.CreatedAt)
	return err
}

func (r *Repository) GetIncidentByID(ctx context.Context, incidentID string) (models.Incident, error) {
	var incident models.Incident
	query := `SELECT incident_id, business_impact, services_affected, users_affected, created_at FROM incidents WHERE incident_id = $1`
	row := r.db.QueryRowContext(ctx, query, incidentID)
	if err := row.Scan(&incident.IncidentID, &incident.BusinessImpact, &incident.ServicesAffected, &incident.UsersAffected, &incident.CreatedAt); err != nil {
		return models.Incident{}, err
	}
	return incident, nil
}

func (r *Repository) SaveImpactResult(ctx context.Context, impact models.Impact) error {
	query := `INSERT INTO impact_results(id, incident_id, severity, business_impact, services_affected, users_affected, calculated_score, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO NOTHING`
	_, err := r.db.ExecContext(ctx, query,
		impact.ID,
		impact.IncidentID,
		impact.Severity,
		impact.BusinessImpact,
		impact.ServicesAffected,
		impact.UsersAffected,
		impact.CalculatedScore,
		impact.CreatedAt)
	return err
}

func (r *Repository) GetImpact(ctx context.Context, id string) (models.Impact, error) {
	var impact models.Impact
	query := `SELECT id, incident_id, severity, business_impact, services_affected, users_affected, calculated_score, created_at FROM impact_results WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)
	if err := row.Scan(&impact.ID, &impact.IncidentID, &impact.Severity, &impact.BusinessImpact, &impact.ServicesAffected, &impact.UsersAffected, &impact.CalculatedScore, &impact.CreatedAt); err != nil {
		return models.Impact{}, err
	}
	return impact, nil
}

func (r *Repository) GetAllImpacts(ctx context.Context) ([]models.Impact, error) {
	query := `SELECT id, incident_id, severity, business_impact, services_affected, users_affected, calculated_score, created_at FROM impact_results`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	impacts := make([]models.Impact, 0)
	for rows.Next() {
		var impact models.Impact
		if err := rows.Scan(&impact.ID, &impact.IncidentID, &impact.Severity, &impact.BusinessImpact, &impact.ServicesAffected, &impact.UsersAffected, &impact.CalculatedScore, &impact.CreatedAt); err != nil {
			return nil, err
		}
		impacts = append(impacts, impact)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return impacts, nil
}

func (r *Repository) DeleteImpact(ctx context.Context, id string) error {
	query := `DELETE FROM impact_results WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *Repository) GetDependencies(ctx context.Context, serviceName string) ([]string, error) {
	query := `SELECT dependent_service FROM dependency_map WHERE service_name = $1`
	rows, err := r.db.QueryContext(ctx, query, serviceName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dependencies []string
	for rows.Next() {
		var dependency string
		if err := rows.Scan(&dependency); err != nil {
			return nil, err
		}
		dependencies = append(dependencies, dependency)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dependencies, nil
}
