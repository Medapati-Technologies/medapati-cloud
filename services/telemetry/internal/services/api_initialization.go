package services

import (
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/api"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
)

func CreateTelemetryAPI(repo *repository.TelemetryRepository) *api.TelemetryAPI {
	return api.NewTelemetryAPI(repo)
}
