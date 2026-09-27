package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	shareddb "github.com/medapati-cloud/medapati-cloud/pkg/database"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/incident"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/middleware"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/storage"
	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/validator"
)

func main() {

	cfg := LoadConfig()

	pgDB, err := shareddb.Connect(shareddb.Config{
		DSN:        cfg.DBURL,
		SchemaName: "validation_service",
	})
	if err != nil {
		log.Fatalf("❌ Failed to connect to PostgreSQL: %v", err)
	}
	defer pgDB.Close()

	// Database migrations must run before the service starts.
	store, err := storage.NewPostgresStore(pgDB)
	if err != nil {
		log.Fatalf("❌ Failed to initialize Postgres storage engine: %v", err)
	}

	nc, err := sharednats.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	var incidentState validator.IncidentStateUpdater
	if cfg.IncidentServiceURL != "" {
		incidentState = incident.NewClient(cfg.IncidentServiceURL)
	}
	manager := validator.NewManager(store, nc, incidentState)

	// pkg/nats manages the subscription internally; Close() drains it.
	if err := manager.Subscribe(); err != nil {
		log.Fatalf("❌ Failed to subscribe to recovery events: %v", err)
	}

	handler := handlers.NewHandler(manager, pgDB, nc)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger())

	router.GET("/health", handler.Health)
	router.GET("/validations", handler.ListValidations)
	router.GET("/validations/:traceId", handler.GetValidation)
	router.GET("/validations/by-recovery/:recoveryId", handler.GetValidationByRecoveryID)
	router.GET("/validations/by-recovery/:recoveryId/status", handler.GetValidationStatus)
	// POST /validations is the sprint-sheet path; /validate/:recoveryId is the original.
	router.POST("/validations", handler.CreateValidation)
	router.POST("/validate/:recoveryId", handler.TriggerValidation)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("🚀 Validation Service running on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Forced shutdown: %v", err)
	}

	log.Println("✅ Server exited cleanly")
}
