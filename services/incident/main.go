package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/handlers"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8002" // Default port from docker-compose.yml
	}

	// Initialize incident store
	store := handlers.NewIncidentStore()

	// Setup routes using Go 1.22+ routing
	http.HandleFunc("GET /health", store.HealthHandler)
	http.HandleFunc("POST /api/v1/incidents", store.CreateIncidentHandler)
	http.HandleFunc("GET /api/v1/incidents", store.GetIncidentsHandler)
	http.HandleFunc("GET /api/v1/incidents/{id}", store.GetIncidentByIDHandler)

	fmt.Printf("🚀 Incident Service running on port %s\n", port)
	fmt.Println("📍 Endpoints:")
	fmt.Println("   GET  /health")
	fmt.Println("   POST /api/v1/incidents")
	fmt.Println("   GET  /api/v1/incidents")
	fmt.Println("   GET  /api/v1/incidents/{id}")

	// Start server (this blocks and keeps service running)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
