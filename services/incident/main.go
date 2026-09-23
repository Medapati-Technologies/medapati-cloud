package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/repository"
)

func main() {
	log.Println("Starting Incident Service...")

	dbURL := getEnv("DB_URL", "postgres://medapati123DB:medapati_cloud@localhost:5432/medapati_cloud?sslmode=disable")
	port := getEnv("PORT", "8005")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	if _, err := db.Exec(`
		CREATE SCHEMA IF NOT EXISTS incident_service;
		SET search_path TO incident_service, public;
		CREATE TABLE IF NOT EXISTS incidents (
			id VARCHAR(50) PRIMARY KEY,
			severity VARCHAR(20) NOT NULL DEFAULT 'low',
			status VARCHAR(30) NOT NULL DEFAULT 'open',
			source VARCHAR(100) NOT NULL DEFAULT 'system',
			title VARCHAR(255) NOT NULL DEFAULT '',
			description TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		);
	`); err != nil {
		log.Fatalf("Failed to initialize incident database schema: %v", err)
	}

	repo := repository.NewIncidentRepository(db)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("GET /api/v1/incidents", func(w http.ResponseWriter, r *http.Request) {
		incidents, err := repo.GetAllIncidents()
		if err != nil {
			http.Error(w, fmt.Sprintf("list incidents: %v", err), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, incidents)
	})
	mux.HandleFunc("GET /api/v1/incidents/", func(w http.ResponseWriter, r *http.Request) {
		incidentID := strings.TrimPrefix(r.URL.Path, "/api/v1/incidents/")
		if incidentID == "" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "incidentId is required"})
			return
		}
		incident, err := repo.GetIncident(incidentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "incident not found"})
				return
			}
			http.Error(w, fmt.Sprintf("get incident: %v", err), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"incidentId":  incident.ID,
			"severity":    incident.Severity,
			"status":      incident.Status,
			"source":      incident.Source,
			"title":       incident.Title,
			"description": incident.Description,
			"createdAt":   incident.CreatedAt,
			"updatedAt":   incident.UpdatedAt,
		})
	})
	mux.HandleFunc("PATCH /api/v1/incidents/{incidentId}/state", func(w http.ResponseWriter, r *http.Request) {
		incidentID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/incidents/"), "/state")
		if incidentID == "" || incidentID == "/state" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incidentId is required"})
			return
		}
		var req struct {
			NewState string `json:"newState"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		newState := strings.TrimSpace(req.NewState)
		if newState == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "newState is required"})
			return
		}
		if _, err := repo.GetIncident(incidentID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				if err := repo.CreateIncident(&models.Incident{
					ID:          incidentID,
					Severity:    "low",
					Status:      "open",
					Source:      "recovery-service",
					Title:       "Incident " + incidentID,
					Description: "Created automatically for lifecycle updates",
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
				}); err != nil {
					http.Error(w, fmt.Sprintf("create incident: %v", err), http.StatusInternalServerError)
					return
				}
			}
		}
		if err := repo.UpdateIncidentStatus(incidentID, newState); err != nil {
			http.Error(w, fmt.Sprintf("update incident status: %v", err), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"incidentId": incidentID, "status": newState})
	})

	log.Printf("Incident Service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "incident-service"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("writeJSON failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
