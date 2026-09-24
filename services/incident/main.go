package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/nats"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://medapati123DB:medapati_cloud@postgres:5432/medapati_cloud?sslmode=disable"
	}

	log.Printf("🔌 Connecting to PostgreSQL at %s...", dbURL)
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to PostgreSQL: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL successfully")

	log.Println("🗄️ Running database migrations...")
	if err := db.AutoMigrate(&models.Incident{}); err != nil {
		log.Fatalf("❌ Failed to run migrations: %v", err)
	}
	log.Println("✅ Database migrations complete")

	incidentEngine := engine.NewIncidentEngine(db)

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://nats:4222"
	}

	log.Printf("📡 Connecting to NATS server at %s...", natsURL)
	publisher, err := nats.NewNatsPublisher(natsURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS: %v", err)
	}
	log.Println("✅ Connected to NATS server successfully")

	// ✅ UPDATED: Pass publisher to the subscriber so it can publish after creating
	subscriber := nats.NewNatsSubscriber(publisher.Conn, incidentEngine, publisher)
	if err := subscriber.Subscribe("correlation.completed"); err != nil {
		log.Fatalf("❌ Failed to subscribe to NATS topic: %v", err)
	}
	log.Println("📡 Subscribed to 'correlation.completed' topic")

	handler := handlers.NewHandler(incidentEngine, publisher)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	port := "8005"
	fmt.Printf("🚀 Incident Service starting on port %s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}
