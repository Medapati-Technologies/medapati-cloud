package main

import (
	"log"
	"net/http"
)

func main() {

	// Load configuration
	cfg := loadConfig()

	// Connect to PostgreSQL
	db, err := ConnectDB(cfg)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	// Connect to NATS
	natsClient, err := ConnectNATS(cfg)
	if err != nil {
		log.Fatal("NATS connection failed:", err)
	}
	defer natsClient.Close()

	// Health endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Incident Service is Healthy"))
	})

	log.Println("--------------------------------")
	log.Println("Incident Service Started")
	log.Println("Listening on port:", cfg.Port)
	log.Println("--------------------------------")

	err = http.ListenAndServe(":"+cfg.Port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
