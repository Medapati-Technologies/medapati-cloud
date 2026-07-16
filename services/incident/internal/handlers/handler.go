package handlers

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

// IncidentStore provides in-memory storage for Sprint 03
type IncidentStore struct {
	mu        sync.RWMutex
	incidents map[string]models.Incident
}

// NewIncidentStore creates a new incident store
func NewIncidentStore() *IncidentStore {
	return &IncidentStore{
		incidents: make(map[string]models.Incident),
	}
}

// HealthHandler handles GET /health
func (s *IncidentStore) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "incident-service",
	})
}

// CreateIncidentHandler handles POST /api/v1/incidents
func (s *IncidentStore) CreateIncidentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var event models.CorrelationEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Use your engine to create the incident
	incident := engine.CreateIncident(event)

	// Store in memory
	s.mu.Lock()
	s.incidents[incident.IncidentID] = incident
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(incident)
}

// GetIncidentsHandler handles GET /api/v1/incidents
func (s *IncidentStore) GetIncidentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var incidentList []models.Incident
	for _, inc := range s.incidents {
		incidentList = append(incidentList, inc)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incidentList)
}

// GetIncidentByIDHandler handles GET /api/v1/incidents/{id}
func (s *IncidentStore) GetIncidentByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from URL (simple approach for Sprint 03)
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing incident ID", http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	incident, exists := s.incidents[id]
	s.mu.RUnlock()

	if !exists {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident)
}
