package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/impact/dependency"
	"github.com/medapati-cloud/medapati-cloud/services/impact/model"
	"github.com/medapati-cloud/medapati-cloud/services/impact/repository"
	"github.com/medapati-cloud/medapati-cloud/services/impact/severity"
)

// AnalyzeImpactRequest represents the incident received by the API.
type AnalyzeImpactRequest struct {
	IncidentID string `json:"incident_id"`
	Service    string `json:"service"`
}

// GetImpactHandler
// Existing handler kept for existing unit tests.
func GetImpactHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/impact/")

	if id == "" {
		http.Error(w, "Impact ID is required", http.StatusBadRequest)
		return
	}

	// Temporary mock data for existing tests.
	impact := model.Impact{
		IncidentID:    id,
		FailedService: "User Service",
		AffectedServices: []string{
			"Warehouse Service",
			"Inventory Service",
			"Bank Service",
			"Notification Service",
			"Payment Service",
			"Order Service",
		},
		Severity: "CRITICAL",
		Status:   "ACTIVE",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(impact)
}

// GetImpactHandlerWithRepository
// GET /api/v1/impact/{id}
//
// Retrieves the impact result from PostgreSQL.
func GetImpactHandlerWithRepository(repo *repository.ImpactRepository) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		id := strings.TrimPrefix(r.URL.Path, "/api/v1/impact/")

		if id == "" {
			http.Error(w, "Impact ID is required", http.StatusBadRequest)
			return
		}

		impact, err := repo.GetImpact(id)

		if err != nil {

			if err == sql.ErrNoRows {
				http.Error(w, "Impact not found", http.StatusNotFound)
				return
			}

			http.Error(
				w,
				"Failed to retrieve impact",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(impact)
	}
}

// AnalyzeImpactHandler
// Existing handler kept for existing unit tests.
func AnalyzeImpactHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request AnalyzeImpactRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	if request.IncidentID == "" || request.Service == "" {
		http.Error(
			w,
			"incident_id and service are required",
			http.StatusBadRequest,
		)
		return
	}

	affected := dependency.FindAffectedComponents(request.Service)

	severityLevel := severity.CalculateSeverity(len(affected))

	impact := model.Impact{
		IncidentID:       request.IncidentID,
		FailedService:    request.Service,
		AffectedServices: affected,
		Severity:         severityLevel,
		Status:           "ACTIVE",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(impact)
}

// AnalyzeImpactHandlerWithRepository
// POST /api/v1/impact/analyze
//
// Calculates the impact and saves the result to PostgreSQL.
func AnalyzeImpactHandlerWithRepository(repo *repository.ImpactRepository) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request AnalyzeImpactRequest

		err := json.NewDecoder(r.Body).Decode(&request)
		if err != nil {
			http.Error(w, "Invalid JSON request", http.StatusBadRequest)
			return
		}

		if request.IncidentID == "" || request.Service == "" {
			http.Error(
				w,
				"incident_id and service are required",
				http.StatusBadRequest,
			)
			return
		}

		// Find affected services.
		affected := dependency.FindAffectedComponents(request.Service)

		// Calculate severity.
		severityLevel := severity.CalculateSeverity(len(affected))

		// Create impact result.
		impact := model.Impact{
			IncidentID:       request.IncidentID,
			FailedService:    request.Service,
			AffectedServices: affected,
			Severity:         severityLevel,
			Status:           "ACTIVE",
		}

		// Save result to PostgreSQL.
		err = repo.SaveImpact(impact)
		if err != nil {
			http.Error(
				w,
				"Failed to save impact",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(impact)
	}
}
