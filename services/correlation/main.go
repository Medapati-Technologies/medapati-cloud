package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/nats-io/nats.go"

	_ "github.com/lib/pq"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/handlers"
	correlationnats "github.com/medapati-cloud/medapati-cloud/services/correlation/nats"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)

func main() {
	log.Println("Starting Correlation Service...")

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	port := getEnv("PORT", "8004")

	dbURL := getEnv(
		"DATABASE_URL",
		"postgres://medapati123DB:medapati_cloud@localhost:5432/medapati_cloud?sslmode=disable",
	)

	natsURL := getEnv("NATS_URL", "nats://localhost:4222")

	// -----------------------------
	// PostgreSQL
	// -----------------------------

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	defer db.Close()

	log.Println("Connected to PostgreSQL")

	// -----------------------------
	// Correlation Service
	// -----------------------------

	svc := service.NewCorrelationService(db)

	// -----------------------------
	// Event Store
	// -----------------------------

	ev := events.NewStore()

	// -----------------------------
	// HTTP Handler
	// -----------------------------

	h := handlers.NewHandler(svc, ev)

	mux := http.NewServeMux()
	h.Register(mux)

	// -----------------------------
	// NATS Connection
	// -----------------------------

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}

	defer nc.Close()

	log.Println("Connected to NATS")

	// -----------------------------
	// NATS Publisher
	// -----------------------------

	publisher := correlationnats.NewPublisher(nc)

	// -----------------------------
	// NATS Subscriber
	// -----------------------------

	subscriber := correlationnats.NewSubscriber(nc)

	if err := subscriber.SubscribeToDetections(
		svc,
		publisher,
		ev,
	); err != nil {
		log.Fatalf("Failed to subscribe to detection events: %v", err)
	}

	// -----------------------------
	// Start HTTP Server
	// -----------------------------

	log.Printf("Correlation Service running on port %s", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
