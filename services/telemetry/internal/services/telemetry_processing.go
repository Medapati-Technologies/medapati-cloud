package services

import (
	"log/slog"
	"strings"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
)

func ProcessHealthEvent(
	nc *nats.Client,
	repo *repository.TelemetryRepository,
	sourceRepo *repository.SourceTelemetryRepository,
	alphaEvent events.Event,
	health models.Health,
) {
	// Alpha sends the failure type in the "service" field.
	// Telemetry treats that value as a failure type.
	failureType := strings.TrimSpace(health.Service)

	if failureType == "" {
		slog.Error("Alpha event did not contain a failure type")
		return
	}

	// Retrieve source telemetry records using the failure type.
	records, err := sourceRepo.GetByFailureType(failureType)
	if err != nil {
		slog.Error(
			"failed to retrieve source telemetry",
			"failure_type", failureType,
			"error", err,
		)
		return
	}

	if len(records) == 0 {
		slog.Warn(
			"no source telemetry found for failure type",
			"failure_type", failureType,
		)
		return
	}

	slog.Info(
		"retrieved source telemetry records",
		"failure_type", failureType,
		"record_count", len(records),
	)

	// Process every matching source telemetry record.
	for _, record := range records {

		// The service name comes from the database record.
		payload := models.Payload{
			FailureType:   record.FailureType,
			Service:       record.Service,
			CPUUsage:      record.CPUUsage,
			MemoryUsage:   record.MemoryUsage,
			ResponseTime:  record.ResponseTime,
			ErrorCount:    record.ErrorCount,
			ServiceStatus: record.ServiceStatus,
		}

		// 1. NORMALIZATION
		NormalizeTelemetry(&payload)

		// 2. VALIDATION
		telemetryCheck := models.Telemetry{
			TraceID:       alphaEvent.TraceID,
			ServiceName:   payload.Service,
			CPUUsage:      payload.CPUUsage,
			MemoryUsage:   payload.MemoryUsage,
			ResponseTime:  payload.ResponseTime,
			ServiceStatus: payload.ServiceStatus == "up",
			Timestamp:     time.Now().UTC(),
		}

		if err := ValidateTelemetry(telemetryCheck); err != nil {

			invalidEvent, eventErr := events.New(
				events.EventTypeTelemetryReceived,
				"telemetry-service",
				alphaEvent.TraceID,
				alphaEvent.CorrelationID,
				payload,
			)

			if eventErr != nil {
				slog.Error(
					"failed to create invalid telemetry event",
					"service", payload.Service,
					"error", eventErr,
				)
				continue
			}

			err = repo.InsertInvalidTelemetry(
				models.TelemetryEvent{
					TraceID:       invalidEvent.TraceID,
					EventID:       invalidEvent.EventID,
					EventType:     invalidEvent.EventType,
					Source:        invalidEvent.Source,
					CorrelationID: invalidEvent.CorrelationID,
					Timestamp:     invalidEvent.Timestamp,
					Payload:       payload,
				},
				err.Error(),
			)

			if err != nil {
				slog.Error(
					"failed to store invalid telemetry",
					"service", payload.Service,
					"error", err,
				)
			}

			if err := repo.InsertLog(models.Log{
				TraceID:     alphaEvent.TraceID,
				ServiceName: payload.Service,
				LogLevel:    "ERROR",
				Message:     "Telemetry validation failed",
				FailureType: payload.FailureType,
				EventTime:   invalidEvent.Timestamp,
			}); err != nil {
				slog.Error(
					"failed to insert validation error log",
					"error", err,
				)
			}

			continue
		}

		// 3. CREATE CHARLIE PAYLOAD
		// Service comes from the database record.
		charliePayload := models.CharlieTelemetry{
			CPUUsage:     payload.CPUUsage,
			MemoryUsage:  payload.MemoryUsage,
			ErrorRate:    float64(payload.ErrorCount),
			ResponseTime: payload.ResponseTime,
			Service:      payload.Service,
		}

		// 4. CREATE NEW CANONICAL EVENT
		pubEvt, err := events.New(
			events.EventTypeTelemetryReceived,
			"telemetry-service",
			alphaEvent.TraceID,
			alphaEvent.CorrelationID,
			charliePayload,
		)

		if err != nil {
			slog.Error(
				"failed to create telemetry event",
				"service", payload.Service,
				"error", err,
			)
			continue
		}

		// 5. STORE PROCESSED TELEMETRY
		storedEvent := models.TelemetryEvent{
			TraceID:       pubEvt.TraceID,
			EventID:       pubEvt.EventID,
			EventType:     pubEvt.EventType,
			Source:        pubEvt.Source,
			CorrelationID: pubEvt.CorrelationID,
			Timestamp:     pubEvt.Timestamp,
			Payload:       payload,
		}

		if err := repo.InsertTelemetry(&storedEvent); err != nil {
			slog.Error(
				"failed to insert telemetry",
				"service", payload.Service,
				"event_id", pubEvt.EventID,
				"error", err,
			)
			continue
		}

		// 6. LOG SUCCESSFUL PROCESSING
		if err := repo.InsertLog(models.Log{
			TraceID:     pubEvt.TraceID,
			ServiceName: payload.Service,
			LogLevel:    "INFO",
			Message:     "Telemetry inserted successfully",
			FailureType: payload.FailureType,
			EventTime:   pubEvt.Timestamp,
		}); err != nil {
			slog.Error(
				"failed to insert telemetry log",
				"event_id", pubEvt.EventID,
				"error", err,
			)
		}

		// 7. PUBLISH USING SHARED NATS PACKAGE
		if err := nc.Publish(
			events.SubjectTelemetryGenerated,
			pubEvt,
		); err != nil {
			slog.Error(
				"failed to publish telemetry.generated",
				"event_id", pubEvt.EventID,
				"service", payload.Service,
				"error", err,
			)
			continue
		}

		slog.Info(
			"published telemetry event",
			"subject", events.SubjectTelemetryGenerated,
			"event_id", pubEvt.EventID,
			"trace_id", pubEvt.TraceID,
			"correlation_id", pubEvt.CorrelationID,
			"service", payload.Service,
		)
	}
}