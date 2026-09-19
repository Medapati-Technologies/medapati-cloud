package main

import (
	"log/slog"
	"net/http"
	"os"

	shareddb "github.com/medapati-cloud/medapati-cloud/pkg/database"
	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/repository"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

func main() {
	config := LoadConfig()

	if config.DBURL == "" {
		slog.Error("DB_URL is required")
		os.Exit(1)
	}

	if config.NATSURL == "" {
		slog.Error("NATS_URL is required")
		os.Exit(1)
	}

	// PostgreSQL
	db, err := shareddb.Connect(
		shareddb.Config{
			DSN:        config.DBURL,
			SchemaName: "recovery_service",
		},
	)

	if err != nil {
		slog.Error(
			"failed to connect to PostgreSQL",
			"error",
			err,
		)
		os.Exit(1)
	}

	defer db.Close()

	repo := repository.NewRecoveryRepository(db)

	if err := repo.EnsureSchema(); err != nil {
		slog.Error(
			"failed to apply recovery schema",
			"error",
			err,
		)
		os.Exit(1)
	}

	// NATS
	nc, err := sharednats.Connect(config.NATSURL)

	if err != nil {
		slog.Error(
			"failed to connect to NATS",
			"error",
			err,
		)
		os.Exit(1)
	}

	defer nc.Close()

	// Event publisher
	publisher := recoveryevents.NewPublisher(nc)

	// Recovery executor
	executor := services.NewRecoveryExecutor()

	// Recovery Service
	recoveryService := services.NewRecoveryService(
		repo,
		publisher,
		executor,
	)

	// Subscribe to Workflow events.
	if err := recoveryevents.SubscribeToWorkflowEvents(
		nc,
		func(event sharedevents.Event) {
			if err := recoveryService.HandleWorkflowStarted(event); err != nil {
				slog.Error(
					"failed to handle workflow event",
					"eventType", event.EventType,
					"error", err,
				)
			}
		},
	); err != nil {
		slog.Error(
			"failed to subscribe to workflow events",
			"error", err,
		)
		os.Exit(1)
	}

	// HTTP routes
	mux := SetupRoutes(
		recoveryService,
		db,
		nc,
	)

	addr := ":" + config.Port

	slog.Info(
		"recovery-service listening",
		"addr",
		addr,
	)

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error(
			"server stopped",
			"error",
			err,
		)
		os.Exit(1)
	}
}