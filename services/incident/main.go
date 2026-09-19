package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/nats"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Load Configuration from .env
	cfg := LoadConfig()

	// 2. Connect to PostgreSQL
	log.Printf("🔌 Connecting to PostgreSQL at %s...", cfg.DB_URL)
	db, err := gorm.Open(postgres.Open(cfg.DB_URL), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	log.Printf("✅ Connected to PostgreSQL successfully")

	// 3. Auto-Migrate Database Schema (Creates tables if they don't exist)
	log.Printf("🗄️ Running database migrations...")
	if err := db.AutoMigrate(&models.Incident{}, &models.EvidenceItem{}); err != nil {
		log.Fatalf(" Failed to migrate database: %v", err)
	}
	log.Printf("✅ Database migrations complete")

	// 4. Initialize Engine and Handlers
	eng := engine.NewIncidentEngine(db)

	// 5. Connect to NATS Server
	log.Printf(" Connecting to NATS server at %s...", cfg.NATS_URL)
	publisher, err := nats.NewNatsPublisher(cfg.NATS_URL)
	if err != nil {
		log.Fatalf(" Failed to connect to NATS: %v", err)
	}
	defer publisher.Conn.Close()

	log.Printf("✅ Connected to NATS server successfully")

	// 6. Initialize Subscriber and start listening for events
	subscriber := nats.NewNatsSubscriber(publisher.Conn, eng)
	if err := subscriber.SubscribeToCorrelation(publisher); err != nil {
		log.Fatalf("❌ Failed to subscribe to NATS: %v", err)
	}

	log.Printf(" Subscribed to 'correlation.completed' topic")

	// 7. Create Handler with Publisher
	handler := handlers.NewHandler(eng, publisher)

	// 8. Setup Router
	mux := http.NewServeMux()

	// Health Check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	// Use the handler's RegisterRoutes method
	handler.RegisterRoutes(mux)

	// 9. Start Server using the PORT from config
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🚀 Incident Service starting on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(addr, mux))
}
