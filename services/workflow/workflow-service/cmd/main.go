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

	"github.com/nats-io/nats.go"

	"workflow-service/internal/config"
	"workflow-service/internal/controller"
	"workflow-service/internal/database"
	"workflow-service/internal/events/consumer"
	"workflow-service/internal/events/producer"
	"workflow-service/internal/repository"
	"workflow-service/internal/router"
	"workflow-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("workflow-service: config error: %v", err)
	}
	log.Printf("workflow-service: starting (environment=%s)", cfg.Environment)

	// Postgres is a hard dependency: if we can't reach it, there is
	// nothing useful this service can do, so we fail fast rather than
	// come up in a broken state.
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("workflow-service: database connection failed: %v", err)
	}
	defer db.Close()

	migrationCtx, cancelMigrations := context.WithTimeout(context.Background(), 30*time.Second)
	if err := database.RunMigrations(migrationCtx, db, cfg.MigrationsPath); err != nil {
		cancelMigrations()
		log.Fatalf("workflow-service: migrations failed: %v", err)
	}
	cancelMigrations()
	log.Println("workflow-service: migrations up to date")

	// NATS is also treated as a hard startup dependency: a Workflow
	// Service that can never publish WorkflowStarted would silently
	// strand Recovery Service downstream, which is worse than failing
	// loudly here. A deployment that wants "start REST-only, connect
	// to the bus later" would need to deliberately relax this.
	natsConn, err := nats.Connect(cfg.NATSURL,
		nats.Name(cfg.ServiceName),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		log.Fatalf("workflow-service: nats connection failed: %v", err)
	}
	defer natsConn.Close()

	// -- wire the layers: repository -> producer -> service -> consumer/controllers --
	repo := repository.NewPostgresWorkflowRepository(db)
	eventProducer := producer.NewNATSProducer(natsConn, cfg.ServiceName)
	workflowService := service.NewWorkflowService(repo, eventProducer)

	impactConsumer := consumer.NewImpactConsumer(natsConn, workflowService)
	if err := impactConsumer.Start(); err != nil {
		log.Fatalf("workflow-service: failed to start event consumer: %v", err)
	}
	defer impactConsumer.Stop()

	workflowController := controller.NewWorkflowController(workflowService)
	healthController := controller.NewHealthController(db, natsConn, cfg.ServiceName)
	handler := router.NewRouter(workflowController, healthController)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("workflow-service: listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("workflow-service: server error: %v", err)
		}
	}()

	// Graceful shutdown: Docker sends SIGTERM on `docker stop`. Wait
	// for it, then give in-flight requests a bounded window to finish
	// before the deferred Close() calls above tear down the NATS
	// subscription and DB pool out from under them.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("workflow-service: shutdown signal received")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("workflow-service: graceful shutdown error: %v", err)
	}
	log.Println("workflow-service: stopped")
}
