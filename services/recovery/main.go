package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"

	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/incident"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/repository"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

// connectDB opens the PostgreSQL pool and checks it is reachable.
func connectDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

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
	db, err := connectDB(config.DBURL)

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

	if err := repo.VerifySchema(); err != nil {
		slog.Error(
			"recovery schema is not migrated",
			"error",
			err,
		)
		os.Exit(1)
	}

	// NATS
	nc, err := nats.Connect(
		config.NATSURL,
		nats.Name("recovery-service"),
		nats.Timeout(5*time.Second),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
	)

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
	executor := services.NewRecoveryExecutorWithDelay(config.StepDelay)

	// Recovery Service
	recoveryService := services.NewRecoveryService(
		repo,
		publisher,
		executor,
		incident.NewClient(config.IncidentServiceURL),
	)

	// Subscribe to Workflow events.
	if err := recoveryevents.SubscribeToWorkflowEvents(
		nc,
		func(event sharedevents.Event) {
			// Run in a goroutine so slow steps do not block the
			// NATS subscription.
			go func() {
				if err := recoveryService.HandleWorkflowStarted(event); err != nil {
					slog.Error(
						"failed to handle workflow event",
						"eventType", event.EventType,
						"error", err,
					)
				}
			}()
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
