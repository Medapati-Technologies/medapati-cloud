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

	"medapati-cloud/internal/config"
	"medapati-cloud/internal/db"
	"medapati-cloud/internal/handlers"
	"medapati-cloud/internal/middleware"
	natsclient "medapati-cloud/internal/nats"
	"medapati-cloud/internal/storage"
	"medapati-cloud/internal/validator"
)

func main() {

	cfg := config.Load()

	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to PostgreSQL: %v", err)
	}
	defer database.Close()

	// Initialize the PostgresStore which sets up database tables automatically
	store, err := storage.NewPostgresStore(database)
	if err != nil {
		log.Fatalf("❌ Failed to initialize Postgres storage engine: %v", err)
	}

	nc, err := natsclient.Connect(cfg)
	if err != nil {
		log.Println("⚠️ NATS connection failed:", err)
	} else {
		log.Println("✅ Connected to NATS")
		defer nc.Close()
	}

	manager := validator.NewManager(store, nc)

	if nc != nil {
		sub, err := manager.Subscribe()
		if err != nil {
			log.Println("⚠️ Failed to subscribe to", "events.recovery", ":", err)
		} else {
			defer sub.Unsubscribe()
			log.Println("📥 Subscribed to events.recovery")
		}
	}

	handler := handlers.NewHandler(manager)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger())

	router.GET("/health", handler.Health)
	router.GET("/validations", handler.ListValidations)
	router.GET("/validations/:id", handler.GetValidation)
	router.GET("/validations/by-recovery/:recoveryId", handler.GetValidationByRecoveryID)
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
