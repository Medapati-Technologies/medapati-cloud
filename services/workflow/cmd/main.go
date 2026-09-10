// Command workflow-service is the entrypoint that wires together
// config, database, NATS, the event consumer, and the HTTP server.
// Every dependency here is constructed once, at startup, and passed
// down explicitly (constructor injection) -- nothing reaches for a
// global singleton.

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/config"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/consumer"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/controller"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/database"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/producer"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/router"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("workflow-service: config error: %v", err)
	}

	log.Printf(
		"workflow-service: starting (environment=%s)",
		cfg.Environment,
	)

	// Connect to PostgreSQL.
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf(
			"workflow-service: database connection failed: %v",
			err,
		)
	}
	defer db.Close()

	// Run database migrations.
	migrationCtx, cancelMigrations := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	if err := database.RunMigrations(
		migrationCtx,
		db,
		cfg.MigrationsPath,
	); err != nil {
		cancelMigrations()

		log.Fatalf(
			"workflow-service: migrations failed: %v",
			err,
		)
	}

	cancelMigrations()

	log.Println("workflow-service: migrations up to date")

	// Connect to NATS.
	natsConn, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf(
			"workflow-service: nats connection failed: %v",
			err,
		)
	}

	defer natsConn.Conn.Close()

	// Wire repository -> producer -> service -> consumer/controllers.
	repo := repository.NewPostgresWorkflowRepository(db)

	eventProducer := producer.NewNATSProducer(
		natsConn,
		cfg.ServiceName,
	)

	workflowService := service.NewWorkflowService(
		repo,
		eventProducer,
	)

	// Start ImpactCalculated consumer.
	impactConsumer := consumer.NewImpactConsumer(
		natsConn,
		workflowService,
	)

	if err := impactConsumer.Start(); err != nil {
		log.Fatalf(
			"workflow-service: failed to start event consumer: %v",
			err,
		)
	}

	defer impactConsumer.Stop()

	// Create controllers.
	workflowController := controller.NewWorkflowController(
		workflowService,
	)

	healthController := controller.NewHealthController(
		db,
		cfg.ServiceName,
	)

	// Create HTTP router.
	handler := router.NewRouter(
		workflowController,
		healthController,
	)

	// Create HTTP server.
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start HTTP server.
	go func() {
		log.Printf(
			"workflow-service: listening on :%s",
			cfg.Port,
		)

		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatalf(
				"workflow-service: server error: %v",
				err,
			)
		}
	}()

	// Wait for shutdown signal.
	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-stop

	log.Println("workflow-service: shutdown signal received")

	// Graceful shutdown.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf(
			"workflow-service: graceful shutdown error: %v",
			err,
		)
	}

	log.Println("workflow-service: stopped")
}
