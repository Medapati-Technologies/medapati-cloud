package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/handlers"
)

func main() {
	// 1. Load Configuration from .env
	cfg := LoadConfig()

	// 2. Initialize Engine and Handlers
	eng := engine.NewIncidentEngine()
	handler := handlers.NewHandler(eng)

	// 3. Setup Router
	mux := http.NewServeMux()

	// Health Check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	// API Routes
	mux.HandleFunc("/api/v1/incidents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler.CreateIncident(w, r)
		} else if r.Method == http.MethodGet {
			handler.GetAllIncidents(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Routes with IDs (Get, State, Evidence)
	mux.HandleFunc("/api/v1/incidents/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler.GetIncidentByID(w, r)
		} else if r.Method == http.MethodPatch {
			handler.TransitionState(w, r)
		} else if r.Method == http.MethodPost {
			handler.AddEvidence(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// 4. Start Server using the PORT from config
	addr := fmt.Sprintf(":%s", cfg.Port)
	fmt.Printf("🚀 Incident Service starting on port %s\n", cfg.Port)
	log.Fatal(http.ListenAndServe(addr, mux))
}
