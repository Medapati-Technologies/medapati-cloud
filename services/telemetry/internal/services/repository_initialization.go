package services

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
)

func CreateTelemetryRepositories(db *sql.DB) (
	*repository.TelemetryRepository,
	*repository.SourceTelemetryRepository,
) {
	telemetryRepository := repository.NewTelemetryRepository(db)
	sourceTelemetryRepository := repository.NewSourceTelemetryRepository(db)

	return telemetryRepository, sourceTelemetryRepository
}
