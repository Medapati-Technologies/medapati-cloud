package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	pkgEvents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	pkgNATS "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/repository"
)

type createIncidentRequest struct {
	IncidentID    string `json:"incidentId"`
	Service       string `json:"service"`
	Severity      string `json:"severity"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	TraceID       string `json:"traceId"`
	CorrelationID string `json:"correlationId"`
}

type incidentStateRequest struct {
	NewState string `json:"newState"`
}

type incidentCreatedPayload struct {
	IncidentID string `json:"incidentId"`
	Service    string `json:"service"`
	State      string `json:"state"`
	CreatedAt  string `json:"createdAt"`
}

type server struct {
	repo *repository.IncidentRepository
	nats *pkgNATS.Client
}

func main() {
	cfg := loadConfig()
	db, err := ConnectDB(cfg)
	if err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	natsClient, err := pkgNATS.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("connect to NATS: %v", err)
	}
	defer natsClient.Close()

	s := &server{repo: repository.NewIncidentRepository(db), nats: natsClient}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/v1/incidents", s.incidentsHandler)
	mux.HandleFunc("/api/v1/incidents/", s.incidentHandler)

	log.Printf("Starting Incident Service on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "incident-service"})
}

func (s *server) incidentsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.createIncident(w, r)
	case http.MethodGet:
		incidents, err := s.repo.GetAllIncidents()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, incidents)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) incidentHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/incidents/")
	if strings.HasSuffix(path, "/state") {
		if r.Method != http.MethodPatch {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.updateState(w, r, strings.TrimSuffix(path, "/state"))
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	incident, err := s.repo.GetIncident(strings.Trim(path, "/"))
	if err != nil {
		http.Error(w, "incident not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, incident)
}

func (s *server) createIncident(w http.ResponseWriter, r *http.Request) {
	var request createIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	request.IncidentID = strings.TrimSpace(request.IncidentID)
	request.Service = strings.TrimSpace(request.Service)
	if request.IncidentID == "" || request.Service == "" || request.TraceID == "" || request.CorrelationID == "" {
		http.Error(w, "incidentId, service, traceId, and correlationId are required", http.StatusBadRequest)
		return
	}
	if request.Severity == "" {
		request.Severity = models.SeverityHigh
	}
	if request.Title == "" {
		request.Title = "Incident affecting " + request.Service
	}

	now := time.Now().UTC()
	incident := &models.Incident{
		ID: request.IncidentID, Severity: request.Severity, Status: models.StatusOpen,
		Source: request.Service, Title: request.Title, Description: request.Description,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.CreateIncident(incident); err != nil {
		http.Error(w, "persist incident: "+err.Error(), http.StatusInternalServerError)
		return
	}

	event, err := pkgEvents.New(pkgEvents.EventTypeIncidentCreated, "incident-service", request.TraceID, request.CorrelationID, incidentCreatedPayload{
		IncidentID: incident.ID, Service: request.Service, State: incident.Status, CreatedAt: now.Format(time.RFC3339Nano),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.nats.Publish(pkgEvents.SubjectIncidentCreated, event); err != nil {
		http.Error(w, "publish incident.created: "+err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusCreated, incident)
}

func (s *server) updateState(w http.ResponseWriter, r *http.Request, incidentID string) {
	incidentID = strings.Trim(incidentID, "/")
	var request incidentStateRequest
	if incidentID == "" || json.NewDecoder(r.Body).Decode(&request) != nil || strings.TrimSpace(request.NewState) == "" {
		http.Error(w, "incidentId and newState are required", http.StatusBadRequest)
		return
	}
	incident, err := s.repo.GetIncident(incidentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "incident not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	newState := strings.ToUpper(strings.TrimSpace(request.NewState))
	if !validStateTransition(incident.Status, newState) {
		http.Error(w, fmt.Sprintf("invalid state transition: cannot change from %s to %s", incident.Status, newState), http.StatusBadRequest)
		return
	}
	if err := s.repo.UpdateIncidentStatus(incidentID, newState); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":     "state updated",
		"incidentId": incidentID,
		"newState":   newState,
	})
}

func validStateTransition(current, next string) bool {
	switch current {
	case models.StatusOpen:
		return next == models.StatusInvestigating
	case models.StatusInvestigating:
		return next == models.StatusRecovering || next == models.StatusResolved
	case models.StatusRecovering:
		return next == models.StatusResolved
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}
