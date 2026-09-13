package services

import (
	"log/slog"

	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
)

func InitializeSourceTelemetryData(
	sourceRepo *repository.SourceTelemetryRepository,
) {
	// Create the source telemetry table.
	if err := sourceRepo.CreateTable(); err != nil {
		slog.Error(
			"failed to create source telemetry table",
			"error", err,
		)
		return
	}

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
