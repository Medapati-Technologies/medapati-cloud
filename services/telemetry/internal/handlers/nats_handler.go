package handlers

import (
	"encoding/json"
	"log/slog"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/services"
)

func SubscribeToFailureEvents(
	nc *nats.Client,
	repo *repository.TelemetryRepository,
	sourceRepo *repository.SourceTelemetryRepository,
) error {
	return nc.Subscribe(events.SubjectFailureSimulated, func(e events.Event) {
		var health models.Health

		if err := json.Unmarshal(e.Payload, &health); err != nil {
			slog.Error(
				"failed to unmarshal Alpha health payload",
				"error", err,
			)
			return
		}

		slog.Info(
			"received health event from Alpha",
			"trace_id", e.TraceID,
			"correlation_id", e.CorrelationID,
			"service", health.Service,
			"status", health.Status,
			"version", health.Version,
		)

		services.ProcessHealthEvent(
			nc,
			repo,
			sourceRepo,
			e,
			health,
		)
	})
}
