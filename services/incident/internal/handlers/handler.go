package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

// Handler holds the dependencies for our HTTP handlers
type Handler struct {
	Engine *engine.IncidentEngine
}

// NewHandler creates a new Handler instance
func NewHandler(eng *engine.IncidentEngine) *Handler {
	return &Handler{Engine: eng}
}

// --- Helper to send JSON responses ---
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

// --- API ENDPOINTS ---

// 1. POST /api/v1/incidents (Create Incident)
func (h *Handler) CreateIncident(w http.ResponseWriter, r *http.Request) {
	var event models.CorrelationEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Basic validation per TraceID PDF
	if event.TraceID == "" {
		sendError(w, http.StatusBadRequest, "traceId is required")
		return
	}

	incident := h.Engine.CreateIncident(event)
	sendJSON(w, http.StatusCreated, incident)
}

// 2. GET /api/v1/incidents (Get All)
func (h *Handler) GetAllIncidents(w http.ResponseWriter, r *http.Request) {
	incidents := h.Engine.GetAllIncidents()
	if incidents == nil {
		incidents = []models.Incident{} // Return empty array instead of null
	}
	sendJSON(w, http.StatusOK, incidents)
}

// 3. GET /api/v1/incidents/{id} (Get One) & Evidence Routes
func (h *Handler) GetIncidentByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL (e.g., /api/v1/incidents/inc-123)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/incidents/")

	// Check if it's an evidence request
	if strings.HasSuffix(id, "/evidence") {
		h.handleGetEvidence(w, r, strings.TrimSuffix(id, "/evidence"))
		return
	}

	incident, err := h.Engine.GetIncident(id)
	if err != nil {
		sendError(w, http.StatusNotFound, err.Error())
		return
	}
	sendJSON(w, http.StatusOK, incident)
}

// 4. PATCH /api/v1/incidents/{id}/state (Transition State)
func (h *Handler) TransitionState(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/incidents/")
	id = strings.TrimSuffix(id, "/state")

	var req struct {
		NewState models.IncidentState `json:"newState"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if err := h.Engine.TransitionState(id, req.NewState); err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	sendJSON(w, http.StatusOK, map[string]string{"status": "state updated"})
}

// 5. POST /api/v1/incidents/{id}/evidence (Add Evidence)
func (h *Handler) AddEvidence(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/incidents/")
	id = strings.TrimSuffix(id, "/evidence")

	var evidence models.EvidenceItem
	if err := json.NewDecoder(r.Body).Decode(&evidence); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Auto-fill timestamp if missing
	if evidence.Timestamp.IsZero() {
		evidence.Timestamp = time.Now()
	}

	if err := h.Engine.AddEvidence(id, evidence); err != nil {
		sendError(w, http.StatusNotFound, err.Error())
		return
	}

	sendJSON(w, http.StatusCreated, evidence)
}

// Helper for GET /evidence
func (h *Handler) handleGetEvidence(w http.ResponseWriter, r *http.Request, id string) {
	incident, err := h.Engine.GetIncident(id)
	if err != nil {
		sendError(w, http.StatusNotFound, err.Error())
		return
	}
	sendJSON(w, http.StatusOK, incident.Evidence)
}
