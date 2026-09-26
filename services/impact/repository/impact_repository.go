package repository

import (
	"database/sql"

	"impact/model"
)

type ImpactRepository struct {
	DB *sql.DB
}

func NewImpactRepository(db *sql.DB) *ImpactRepository {
	return &ImpactRepository{
		DB: db,
	}
}

func (r *ImpactRepository) SaveImpact(impact model.Impact) error {
	if _, err := r.DB.Exec(`
		INSERT INTO impact_service.incidents
			(incident_id, business_impact, services_affected, users_affected, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (incident_id) DO NOTHING
	`,
		impact.IncidentID,
		len(impact.AffectedServices),
		len(impact.AffectedServices),
		0,
	); err != nil {
		return err
	}

	_, err := r.DB.Exec(`
		INSERT INTO impact_service.impact_results
			(id, incident_id, severity, business_impact, services_affected, users_affected, calculated_score, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (incident_id) DO UPDATE
		SET severity = EXCLUDED.severity,
		    business_impact = EXCLUDED.business_impact,
		    services_affected = EXCLUDED.services_affected,
		    users_affected = EXCLUDED.users_affected,
		    calculated_score = EXCLUDED.calculated_score,
		    created_at = NOW()
	`,
		impact.IncidentID,
		impact.Severity,
		len(impact.AffectedServices),
		len(impact.AffectedServices),
		0,
		float64(len(impact.AffectedServices)),
	)

	return err
}

func (r *ImpactRepository) GetImpact(incidentID string) (*model.Impact, error) {
	var impact model.Impact
	var businessImpact int
	var servicesAffected int
	var usersAffected int
	var calculatedScore float64

	err := r.DB.QueryRow(`
		SELECT incident_id, severity, business_impact, services_affected, users_affected, calculated_score, created_at
		FROM impact_service.impact_results
		WHERE incident_id = $1
	`, incidentID).Scan(
		&impact.IncidentID,
		&impact.Severity,
		&businessImpact,
		&servicesAffected,
		&usersAffected,
		&calculatedScore,
	)

	if err != nil {
		return nil, err
	}

	impact.AffectedServices = make([]string, servicesAffected)
	impact.Status = "ACTIVE"
	return &impact, nil
}

func joinServices(services []string) string {
	result := ""

	for i, service := range services {
		if i > 0 {
			result += ","
		}
		result += service
	}

	return result
}

func splitServices(value string) []string {
	if value == "" {
		return []string{}
	}

	result := []string{}
	current := ""

	for _, char := range value {
		if char == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(char)
		}
	}

	result = append(result, current)

	return result
}
