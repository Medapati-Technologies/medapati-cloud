package repository

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/services/impact/model"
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
	_, err := r.DB.Exec(`
		INSERT INTO impact_service.impact_results
			(incident_id, failed_service, affected_services, severity, status)
		VALUES ($1, $2, $3, $4, $5)
	`,
		impact.IncidentID,
		impact.FailedService,
		joinServices(impact.AffectedServices),
		impact.Severity,
		impact.Status,
	)

	return err
}

func (r *ImpactRepository) GetImpact(incidentID string) (*model.Impact, error) {
	var impact model.Impact
	var affectedServices string

	err := r.DB.QueryRow(`
		SELECT incident_id, failed_service, affected_services, severity, status
		FROM impact_service.impact_results
		WHERE incident_id = $1
	`, incidentID).Scan(
		&impact.IncidentID,
		&impact.FailedService,
		&affectedServices,
		&impact.Severity,
		&impact.Status,
	)

	if err != nil {
		return nil, err
	}

	impact.AffectedServices = splitServices(affectedServices)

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
