package events

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	pkgEvents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	pkgNATS "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"impact/dependency"
	"impact/model"
	"impact/repository"
	"impact/severity"
)

type IncidentCreatedPayload struct {
	IncidentID string `json:"incidentId"`
	Service    string `json:"service"`
	State      string `json:"state"`
	CreatedAt  string `json:"createdAt"`
}

type ImpactCalculatedPayload struct {
	IncidentID       string   `json:"incidentId"`
	Severity         string   `json:"severity"`
	AffectedServices []string `json:"affectedServices"`
	Service          string   `json:"-"`
}

func ProcessIncidentCreatedEvent(event pkgEvents.Event) (ImpactCalculatedPayload, error) {
	var payload IncidentCreatedPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return ImpactCalculatedPayload{}, fmt.Errorf("decode incident.created payload: %w", err)
	}

	if payload.IncidentID == "" {
		return ImpactCalculatedPayload{}, fmt.Errorf("incidentId is required")
	}
	if payload.Service == "" {
		payload.Service = LoadConfiguredServiceName()
	}
	if payload.Service == "" {
		return ImpactCalculatedPayload{}, fmt.Errorf("service is required")
	}

	affected := dependency.FindAffectedComponents(payload.Service)
	severityLevel := severity.CalculateSeverity(len(affected))

	return ImpactCalculatedPayload{
		IncidentID:       payload.IncidentID,
		Service:          payload.Service,
		Severity:         severityLevel,
		AffectedServices: affected,
	}, nil
}

func LoadConfiguredServiceName() string {
	for _, candidate := range []string{
		os.Getenv("INCIDENT_AFFECTED_SERVICE"),
		os.Getenv("SERVICE_NAME"),
		"services/incident/config/affected_service.txt",
	} {
		if candidate == "" {
			continue
		}
		if strings.HasSuffix(candidate, ".txt") {
			content, err := os.ReadFile(candidate)
			if err == nil {
				return strings.TrimSpace(string(content))
			}
		}
		return strings.TrimSpace(candidate)
	}
	return "payment-service"
}

func StartIncidentSubscriber(
	natsClient *pkgNATS.Client,
	repo *repository.ImpactRepository,
) error {
	if err := natsClient.Flush(); err != nil {
		return fmt.Errorf("flush NATS connection before subscription: %w", err)
	}
	return natsClient.Subscribe(
		pkgEvents.SubjectIncidentCreated,
		func(event pkgEvents.Event) {
			slog.Info("Incident event received", "eventType", event.EventType, "traceId", event.TraceID, "source", event.Source)

			impactPayload, err := ProcessIncidentCreatedEvent(event)
			if err != nil {
				slog.Error("failed to parse incident.created event", "error", err, "traceId", event.TraceID)
				return
			}

			slog.Info("Impact processing started", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "service", impactPayload.Service)

			if repo != nil {
				impact := model.Impact{
					IncidentID:       impactPayload.IncidentID,
					FailedService:    impactPayload.Service,
					AffectedServices: impactPayload.AffectedServices,
					Severity:         impactPayload.Severity,
					Status:           "ACTIVE",
				}
				if err := repo.SaveImpact(impact); err != nil {
					slog.Error("failed to save impact result", "incidentId", impactPayload.IncidentID, "error", err, "traceId", event.TraceID)
					return
				}
			}

			slog.Info("Impact calculation completed", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "severity", impactPayload.Severity, "affectedServices", len(impactPayload.AffectedServices))

			impactEvent, err := pkgEvents.New(
				pkgEvents.EventTypeImpactCalculated,
				"impact-service",
				event.TraceID,
				event.CorrelationID,
				impactPayload,
			)
			if err != nil {
				slog.Error("failed to create ImpactCalculated event", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "error", err)
				return
			}

			if err := natsClient.Publish(pkgEvents.SubjectImpactAssessed, impactEvent); err != nil {
				slog.Error("failed to publish ImpactCalculated event", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "error", err)
				return
			}
			slog.Info("Impact event published", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "subject", pkgEvents.SubjectImpactAssessed, "severity", impactPayload.Severity)

			if err := UpdateIncidentState(context.Background(), IncidentStateEndpoint(impactPayload.IncidentID), "INVESTIGATING"); err != nil {
				slog.Error("failed to update incident state", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "error", err)
				return
			}
			slog.Info("Incident state update requested", "incidentId", impactPayload.IncidentID, "traceId", event.TraceID, "newState", "INVESTIGATING")
		},
	)
}

func IncidentStateEndpoint(incidentID string) string {
	baseURL := os.Getenv("INCIDENT_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8005"
	}
	return strings.TrimRight(baseURL, "/") + "/api/v1/incidents/" + incidentID + "/state"
}

func UpdateIncidentState(ctx context.Context, endpoint string, newState string) error {
	payload := map[string]string{"newState": newState}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode state payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create PATCH request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("PATCH incident state failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		bodyBytes, _ := io.ReadAll(response.Body)
		return fmt.Errorf("PATCH incident state returned %s: %s", response.Status, strings.TrimSpace(string(bodyBytes)))
	}

	return nil
}
