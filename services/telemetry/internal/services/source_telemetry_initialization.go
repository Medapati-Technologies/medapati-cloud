package services

import (
	"log/slog"

	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
)

func InitializeSourceTelemetryData(
	sourceRepo *repository.SourceTelemetryRepository,
) {
	// Initialize source telemetry data.
	if err := sourceRepo.InsertSourceTelemetry(); err != nil {
		slog.Error(
			"failed to initialize source telemetry",
			"error", err,
		)
		return
	}

	slog.Info("source telemetry initialized")
}
