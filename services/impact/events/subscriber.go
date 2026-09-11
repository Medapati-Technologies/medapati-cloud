package events

import (
	"encoding/json"
	"log/slog"

	pkgEvents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	pkgNATS "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/impact/dependency"
	"github.com/medapati-cloud/medapati-cloud/services/impact/model"
	"github.com/medapati-cloud/medapati-cloud/services/impact/repository"
	"github.com/medapati-cloud/medapati-cloud/services/impact/severity"
)

type IncidentCreatedPayload struct {
	IncidentID    string `json:"incidentId"`
	FailedService string `json:"failedService"`
}

type ImpactCalculatedPayload struct {
	IncidentID       string   `json:"incidentId"`
	FailedService    string   `json:"failedService"`
	AffectedServices []string `json:"affectedServices"`
	Severity         string   `json:"severity"`
	Status           string   `json:"status"`
}

func StartIncidentSubscriber(
	natsClient *pkgNATS.Client,
	repo *repository.ImpactRepository,
) error {
	return natsClient.Subscribe(
		pkgEvents.SubjectIncidentCreated,
		func(event pkgEvents.Event) {

			// Decode IncidentCreated payload
			var payload IncidentCreatedPayload

			if err := json.Unmarshal(event.Payload, &payload); err != nil {
				slog.Error(
					"failed to decode IncidentCreated payload",
					"error", err,
				)
				return
			}

			if payload.IncidentID == "" || payload.FailedService == "" {
				slog.Error("invalid IncidentCreated payload")
				return
			}

			// Perform dependency analysis
			affected := dependency.FindAffectedComponents(
				payload.FailedService,
			)

			// Calculate severity
			severityLevel := severity.CalculateSeverity(len(affected))

			// Create impact result
			impact := model.Impact{
				IncidentID:       payload.IncidentID,
				FailedService:    payload.FailedService,
				AffectedServices: affected,
				Severity:         severityLevel,
				Status:           "ACTIVE",
			}

			// Save impact result to PostgreSQL
			if err := repo.SaveImpact(impact); err != nil {
				slog.Error(
					"failed to save impact from IncidentCreated",
					"incidentId", payload.IncidentID,
					"error", err,
				)
				return
			}

			// Create ImpactCalculated event payload
			impactPayload := ImpactCalculatedPayload{
				IncidentID:       impact.IncidentID,
				FailedService:    impact.FailedService,
				AffectedServices: impact.AffectedServices,
				Severity:         impact.Severity,
				Status:           impact.Status,
			}

			// Create canonical event.
			// IMPORTANT:
			// TraceID and CorrelationID are passed through from
			// the incoming IncidentCreated event.
			impactEvent, err := pkgEvents.New(
				pkgEvents.EventTypeImpactCalculated,
				"impact-service",
				event.TraceID,
				event.CorrelationID,
				impactPayload,
			)
			if err != nil {
				slog.Error(
					"failed to create ImpactCalculated event",
					"incidentId", payload.IncidentID,
					"error", err,
				)
				return
			}

			// Publish ImpactCalculated to NATS
			if err := natsClient.Publish(
				pkgEvents.SubjectImpactAssessed,
				impactEvent,
			); err != nil {
				slog.Error(
					"failed to publish ImpactCalculated event",
					"incidentId", payload.IncidentID,
					"error", err,
				)
				return
			}

			slog.Info(
				"ImpactCalculated event published",
				"incidentId", impact.IncidentID,
				"failedService", impact.FailedService,
				"affectedServices", len(affected),
				"severity", severityLevel,
			)
		},
	)
}
