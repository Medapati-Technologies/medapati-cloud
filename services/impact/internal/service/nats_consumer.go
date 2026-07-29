package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"impact/internal/models"
	"impact/internal/repository"
)

type IncidentCreatedPayload struct {
	IncidentID       string `json:"incident_id"`
	BusinessImpact   int    `json:"business_impact"`
	ServicesAffected int    `json:"services_affected"`
	UsersAffected    int    `json:"users_affected"`
}

func StartIncidentCreatedSubscriber(ctx context.Context, client *nats.Client, repo *repository.Repository) error {
	return client.Subscribe(events.SubjectIncidentCreated, func(e events.Event) {
		var payload IncidentCreatedPayload
		if err := json.Unmarshal(e.Payload, &payload); err != nil {
			slog.Error("invalid incident.created payload", "error", err, "event_id", e.EventID)
			return
		}

		if payload.IncidentID == "" || payload.BusinessImpact < 0 || payload.ServicesAffected < 0 || payload.UsersAffected < 0 {
			slog.Error("invalid incident.created payload fields", "event_id", e.EventID)
			return
		}

		if e.EventType != events.EventTypeIncidentCreated {
			slog.Error("unexpected event type on incident.created subject", "event_type", e.EventType, "event_id", e.EventID)
			return
		}

		incident := models.Incident{
			IncidentID:       payload.IncidentID,
			BusinessImpact:   payload.BusinessImpact,
			ServicesAffected: payload.ServicesAffected,
			UsersAffected:    payload.UsersAffected,
			CreatedAt:        time.Now().UTC(),
		}

		if err := repo.SaveIncident(ctx, incident); err != nil {
			slog.Error("failed to save incident", "error", err, "incident_id", payload.IncidentID)
			return
		}

		slog.Info("incident.created event persisted", "incident_id", payload.IncidentID)
	})
}
