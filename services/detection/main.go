package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/medapati-cloud/medapati-cloud/services/detection/api"
	"github.com/medapati-cloud/medapati-cloud/services/detection/config"
	"github.com/medapati-cloud/medapati-cloud/services/detection/database"
	"github.com/medapati-cloud/medapati-cloud/services/detection/nats"
	gonats "github.com/nats-io/nats.go"
)

func main() {
	// 1. Load Configuration
	cfg := config.Load()
	cfg.Log()

	// 2. Initialize Database (This defines 'db'!)
	db := database.InitDB(cfg.DatabaseURL)

	// 3. Connect to NATS
	nc, err := gonats.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS at %s: %v", cfg.NATSURL, err)
	}
	defer nc.Close()
	log.Printf("✅ Connected to NATS at %s", cfg.NATSURL)

	// 4. Setup NATS Subjects
	subSubject := "telemetry.generated" // Incoming from Bravo team
	pubSubject := "detection.created"   // Outgoing to Correlation service

	// 5. Initialize Publisher and Subscriber
	publisher := nats.NewPublisher(nc, pubSubject)
	subscriber := nats.NewSubscriber(nc, cfg, subSubject, pubSubject, publisher, db)

	if err := subscriber.Subscribe(); err != nil {
		log.Fatalf("❌ Failed to subscribe to NATS subject %s: %v", subSubject, err)
	}

	// 6. Start HTTP Server
	router := api.NewRouter(db)
	go func() {
		addr := ":" + cfg.Port
		fmt.Printf("🚀 Detection service HTTP API running on http://localhost%s\n", addr)
		if err := http.ListenAndServe(addr, router); err != nil {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// 7. Graceful Shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("🛑 Shutting down gracefully...")
}
