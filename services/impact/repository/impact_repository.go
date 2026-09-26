package repository

import (
	"database/sql"
	"time"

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
			(id, incident_id, failed_service, severity, business_impact, services_affected, affected_services, users_affected, calculated_score, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, NOW())
		ON CONFLICT (incident_id) DO UPDATE
		SET failed_service = EXCLUDED.failed_service,
		    severity = EXCLUDED.severity,
		    business_impact = EXCLUDED.business_impact,
		    services_affected = EXCLUDED.services_affected,
		    affected_services = EXCLUDED.affected_services,
		    users_affected = EXCLUDED.users_affected,
		    calculated_score = EXCLUDED.calculated_score,
		    created_at = NOW()
	`,
		impact.IncidentID,
		impact.FailedService,
		impact.Severity,
		len(impact.AffectedServices),
		len(impact.AffectedServices),
		joinServices(impact.AffectedServices),
		0,
		float64(len(impact.AffectedServices)),
	)

	return err
}

func (r *ImpactRepository) GetImpact(incidentID string) (*model.Impact, error) {
	var impact model.Impact
	var businessImpact int
	var servicesAffected int
	var affectedServices string
	var usersAffected int
	var calculatedScore float64
	var createdAt time.Time

	err := r.DB.QueryRow(`
		SELECT incident_id, failed_service, severity, business_impact, services_affected, affected_services, users_affected, calculated_score, created_at
		FROM impact_service.impact_results
		WHERE incident_id = $1
	`, incidentID).Scan(
		&impact.IncidentID,
		&impact.FailedService,
		&impact.Severity,
		&businessImpact,
		&servicesAffected,
		&affectedServices,
		&usersAffected,
		&calculatedScore,
		&createdAt,
	)

	if err != nil {
		return nil, err
	}

	impact.AffectedServices = splitServices(affectedServices)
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
