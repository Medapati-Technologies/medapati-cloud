package main

import (
	"log"
	"log/slog"

	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
	impactevents "github.com/medapati-cloud/medapati-cloud/services/impact/events"
	"github.com/medapati-cloud/medapati-cloud/services/impact/repository"
)

func main() {
	cfg := loadConfig()

	slog.Info("Starting Impact Service",
		"port", cfg.Port,
		"environment", cfg.Env,
	)

	// Connect to PostgreSQL
	db, err := connectDB(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	slog.Info("Database connected successfully")

	// Connect to NATS
	natsClient, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("failed to connect to NATS: %v", err)
	}
	defer natsClient.Close()

	slog.Info("NATS connected successfully")

	// Create repository for Impact Service
	impactRepo := repository.NewImpactRepository(db)

	// Start IncidentCreated subscriber
	if err := impactevents.StartIncidentSubscriber(natsClient, impactRepo); err != nil {
		log.Fatalf("failed to start IncidentCreated subscriber: %v", err)
	}

	slog.Info("IncidentCreated subscriber started")

	// Start Impact Service HTTP server
	startServer(cfg.Port, db, natsClient)

}
