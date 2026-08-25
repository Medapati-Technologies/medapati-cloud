package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/handlers"
)

func main() {
	// 1. Initialize Engine and Handlers
	eng := engine.NewIncidentEngine()
	handler := handlers.NewHandler(eng)

	// 2. Setup Router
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

	// 3. Start Server
	port := "8002"
	fmt.Printf("🚀 Incident Service starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
