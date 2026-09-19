package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/incident/engine"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/nats"
	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

type Handler struct {
	Engine    *engine.IncidentEngine
	Publisher *nats.NatsPublisher
}

func NewHandler(eng *engine.IncidentEngine, pub *nats.NatsPublisher) *Handler {
	return &Handler{
		Engine:    eng,
		Publisher: pub,
	}
}

func extractIncidentID(path string) string {
	path = strings.TrimPrefix(path, "/api/v1/incidents/")
	path = strings.TrimSuffix(path, "/")
	path = strings.TrimSuffix(path, "/state")
	path = strings.TrimSuffix(path, "/evidence")
	return strings.TrimSpace(path)
}

func (h *Handler) CreateIncident(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req models.CorrelationEvent
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid JSON body"}`, http.StatusBadRequest)
		return
	}
	incident := h.Engine.CreateIncident(req)
	if h.Publisher != nil {
		if err := h.Publisher.PublishIncidentCreated(incident); err != nil {
			fmt.Printf("⚠️ Failed to publish incident.created: %v\n", err)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(incident)
}

func (h *Handler) GetAllIncidents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	incidents := h.Engine.GetAllIncidents()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incidents)
}

func (h *Handler) GetIncidentByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	incidentID := extractIncidentID(r.URL.Path)
	if incidentID == "" {
		http.Error(w, `{"error": "incident ID is required"}`, http.StatusBadRequest)
		return
	}
	incident, err := h.Engine.GetIncident(incidentID)
	if err != nil {
		http.Error(w, `{"error": "incident not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident)
}

func (h *Handler) TransitionState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	incidentID := extractIncidentID(r.URL.Path)
	if incidentID == "" {
		http.Error(w, `{"error": "incident ID is required"}`, http.StatusBadRequest)
		return
	}
	var req struct {
		NewState string `json:"newState"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid JSON body"}`, http.StatusBadRequest)
		return
	}
	err := h.Engine.TransitionState(incidentID, models.IncidentState(req.NewState))
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":     "state updated",
		"incidentId": incidentID,
		"newState":   req.NewState,
	})
}

func (h *Handler) AddEvidence(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	incidentID := extractIncidentID(r.URL.Path)
	if incidentID == "" {
		http.Error(w, `{"error": "incident ID is required"}`, http.StatusBadRequest)
		return
	}
	var req struct {
		DetectionID string                 `json:"detectionId"`
		MetricData  map[string]interface{} `json:"metricData"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid JSON body"}`, http.StatusBadRequest)
		return
	}
	evidence := models.EvidenceItem{
		ID:          fmt.Sprintf("evd-%d", time.Now().UnixNano()),
		DetectionID: req.DetectionID,
		Source:      "detection-service",
		Timestamp:   time.Now().UTC(),
		MetricData:  req.MetricData,
	}
	err := h.Engine.AddEvidence(incidentID, evidence)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(evidence)
}

func (h *Handler) GetEvidence(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	incidentID := extractIncidentID(r.URL.Path)
	if incidentID == "" {
		http.Error(w, `{"error": "incident ID is required"}`, http.StatusBadRequest)
		return
	}
	incident, err := h.Engine.GetIncident(incidentID)
	if err != nil {
		http.Error(w, `{"error": "incident not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident.Evidence)
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/incidents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.CreateIncident(w, r)
		} else if r.Method == http.MethodGet {
			h.GetAllIncidents(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v1/incidents/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/state") {
			h.TransitionState(w, r)
		} else if strings.HasSuffix(path, "/evidence") {
			if r.Method == http.MethodPost {
				h.AddEvidence(w, r)
			} else if r.Method == http.MethodGet {
				h.GetEvidence(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		} else {
			h.GetIncidentByID(w, r)
		}
	})
}
