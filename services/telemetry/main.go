package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/database"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/api"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/services"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := loadConfig()

	slog.Info("starting telemetry service", "port", cfg.Port)

	// Connect to PostgreSQL.
	db, err := services.ConnectToDatabase(database.Config{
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

	if err := repository.InitializeTables(db); err != nil {
		slog.Error("failed to initialize database tables", "error", err)
		os.Exit(1)
	}

	// Connect to NATS.
	nc, err := services.ConnectToNATS(cfg.NATSURL)
	if err != nil {
		slog.Error("nats connection failed", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	// Create repositories.
	repo, sourceRepo := services.CreateTelemetryRepositories(db)
	if err := sourceRepo.InsertSourceTelemetry(); err != nil {
		slog.Error("failed to initialize source telemetry data", "error", err)
		os.Exit(1)
	}

	// Create API handler.
	telemetryAPI := services.CreateTelemetryAPI(repo)

	// Initialize source telemetry data.
	services.InitializeSourceTelemetryData(sourceRepo)

	// Subscribe to Alpha's failure/situation events.
	if err := handlers.SubscribeToFailureEvents(
		nc,
		repo,
		sourceRepo,
	); err != nil {
		slog.Error(
			"failed to subscribe to failure.simulated",
			"error", err,
		)
		os.Exit(1)
	}

	// Register all HTTP routes.
	mux := api.RegisterRoutes(db, telemetryAPI)

	if err := services.StartHTTPServer(cfg.Port, mux); err != nil {
		slog.Error("server crashed", "error", err)
		os.Exit(1)
	}
}
