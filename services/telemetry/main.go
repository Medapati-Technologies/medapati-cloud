package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/medapati-cloud/medapati-cloud/pkg/database"
	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	pkghttp "github.com/medapati-cloud/medapati-cloud/pkg/http"
	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/services"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := loadConfig()

	slog.Info("starting telemetry service", "port", cfg.Port)

	// Connect to PostgreSQL via shared package
	db, err := database.Connect(database.Config{
		DSN:             cfg.DBURL,
		SchemaName:      cfg.SchemaName,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	})
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Connect to NATS via shared package
	nc, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		slog.Error("nats connection failed", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	repo := repository.NewTelemetryRepository(db)

	// Subscribe to Alpha's failure/situation events via NATS
	err = nc.Subscribe(events.SubjectFailureSimulated, func(e events.Event) {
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

		processHealthEvent(nc, repo, e, health)
	})

	if err != nil {
		slog.Error(
			"failed to subscribe to failure.simulated",
			"error", err,
		)
	}

	// HTTP Routes
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if err := database.HealthCheck(db); err != nil {
			pkghttp.Error(
				w,
				http.StatusServiceUnavailable,
				"database down",
			)
			return
		}

		pkghttp.JSON(
			w,
			http.StatusOK,
			"telemetry-service healthy",
			map[string]string{
				"status": "ok",
			},
		)
	})

	mux.HandleFunc("/telemetry", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.Method == http.MethodGet {
			evts, err := repo.GetAllTelemetry()
			if err != nil {
				pkghttp.Error(
					w,
					http.StatusInternalServerError,
					err.Error(),
				)
				return
			}

			pkghttp.JSON(
				w,
				http.StatusOK,
				"telemetry fetched",
				evts,
			)
			return
		}

		if r.Method == http.MethodPost {
			var event models.TelemetryEvent

			if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
				pkghttp.Error(
					w,
					http.StatusBadRequest,
					"Invalid JSON",
				)
				return
			}

			if err := repo.InsertTelemetry(&event); err != nil {
				pkghttp.Error(
					w,
					http.StatusInternalServerError,
					"Failed to insert telemetry",
				)
				return
			}

			pkghttp.JSON(
				w,
				http.StatusCreated,
				"Telemetry inserted successfully",
				nil,
			)
			return
		}

		pkghttp.Error(
			w,
			http.StatusMethodNotAllowed,
			"Method Not Allowed",
		)
	})

	mux.HandleFunc("/telemetry/", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		id := strings.TrimPrefix(r.URL.Path, "/telemetry/")

		event, err := repo.GetTelemetryByID(id)
		if err != nil {
			pkghttp.Error(
				w,
				http.StatusNotFound,
				"Telemetry not found",
			)
			return
		}

		pkghttp.JSON(
			w,
			http.StatusOK,
			"telemetry found",
			event,
		)
	})

	mux.HandleFunc("/telemetry/time", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		start := r.URL.Query().Get("start")
		end := r.URL.Query().Get("end")

		if start == "" || end == "" {
			pkghttp.Error(
				w,
				http.StatusBadRequest,
				"Both start and end parameters are required",
			)
			return
		}

		eventsList, err := repo.GetTelemetryByTime(start, end)
		if err != nil {
			pkghttp.Error(
				w,
				http.StatusInternalServerError,
				"Failed to fetch telemetry",
			)
			return
		}

		pkghttp.JSON(
			w,
			http.StatusOK,
			"telemetry time range fetched",
			eventsList,
		)
	})

	slog.Info("telemetry service running", "port", cfg.Port)

	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		slog.Error("server crashed", "error", err)
		os.Exit(1)
	}
}

func processHealthEvent(
	nc *nats.Client,
	repo *repository.TelemetryRepository,
	alphaEvent events.Event,
	health models.Health,
) {
	serviceName := strings.TrimSpace(
		strings.ToLower(health.Service),
	)

	statusName := strings.TrimSpace(
		strings.ToLower(health.Status),
	)

	// Read the fake telemetry data.
	data, err := os.ReadFile("events.json")
	if err != nil {
		slog.Error(
			"failed to read events.json",
			"error", err,
		)
		return
	}

	var eventFile models.EventFile

	if err := json.Unmarshal(data, &eventFile); err != nil {
		slog.Error(
			"failed to unmarshal events.json",
			"error", err,
		)
		return
	}

	// Find the fake telemetry record corresponding
	// to Alpha's service and status.
	for i := range eventFile.Events {
		event := &eventFile.Events[i]

		services.NormalizeTelemetry(&event.Payload)

		if event.Payload.Service != serviceName ||
			event.Payload.ServiceStatus != statusName {
			continue
		}

		eventTime := alphaEvent.Timestamp

		telemetryCheck := models.Telemetry{
			TraceID:       alphaEvent.TraceID,
			ServiceName:   event.Payload.Service,
			CPUUsage:      event.Payload.CPUUsage,
			MemoryUsage:   event.Payload.MemoryUsage,
			ResponseTime:  event.Payload.ResponseTime,
			ServiceStatus: event.Payload.ServiceStatus == "up",
			Timestamp:     eventTime,
		}

		// Validate the telemetry obtained from events.json.
		if err := services.ValidateTelemetry(telemetryCheck); err != nil {
			_ = repo.InsertInvalidTelemetry(
				*event,
				err.Error(),
			)

			_ = repo.InsertLog(models.Log{
				TraceID:     alphaEvent.TraceID,
				ServiceName: event.Payload.Service,
				LogLevel:    "ERROR",
				Message:     err.Error(),
				FailureType: event.Payload.FailureType,
				EventTime:   eventTime,
			})

			continue
		}

		// Attach Alpha's event metadata to the telemetry record.
		event.TraceID = alphaEvent.TraceID
		event.EventID = "evt-" + uuid.NewString()
		event.Timestamp = eventTime
		event.CorrelationID = alphaEvent.CorrelationID
		if err := repo.InsertTelemetry(event); err != nil {
			slog.Error(
				"failed to insert telemetry",
				"error", err,
			)
			continue
		}

		_ = repo.InsertLog(models.Log{
			TraceID:     alphaEvent.TraceID,
			ServiceName: event.Payload.Service,
			LogLevel:    "INFO",
			Message:     "Telemetry inserted successfully",
			FailureType: event.Payload.FailureType,
			EventTime:   eventTime,
		})

		// Create a canonical event using the shared event contract.
		charliePayload := models.CharlieTelemetry{
			CPUUsage:     event.Payload.CPUUsage,
			MemoryUsage:  event.Payload.MemoryUsage,
			ErrorRate:    float64(event.Payload.ErrorCount),
			ResponseTime: event.Payload.ResponseTime,
			Service:      event.Payload.Service,
		}

		pubEvt, err := events.New(
			events.EventTypeTelemetryReceived,
			"telemetry-service",
			alphaEvent.TraceID,
			alphaEvent.CorrelationID,
			charliePayload,
		)

		if err != nil {
			slog.Error(
				"failed to create telemetry canonical event",
				"error", err,
			)
			return
		}

		pubEvt.EventID = event.EventID

		// Publish telemetry to Team Charlie.
		if err := nc.Publish(
			events.SubjectTelemetryGenerated,
			pubEvt,
		); err != nil {
			slog.Error(
				"failed to publish telemetry.generated",
				"error", err,
			)
			return
		}

		slog.Info(
			"published telemetry event",
			"subject", events.SubjectTelemetryGenerated,
			"trace_id", alphaEvent.TraceID,
			"correlation_id", alphaEvent.CorrelationID,
			"service", event.Payload.Service,
		)

		break
	}
}
