package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)

type Handler struct {
	svc *service.CorrelationService
	ev  *events.Store
}

func NewHandler(svc *service.CorrelationService, ev *events.Store) *Handler {
	return &Handler{svc: svc, ev: ev}
}

type detectionRequest struct {
	DetectionID string `json:"detection_id"`
	TraceID     string `json:"trace_id"`
	Service     string `json:"service"`
	Category    string `json:"category"`
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/correlation", h.CreateCorrelation)
	mux.HandleFunc("/correlations", h.ListCorrelations)
	mux.HandleFunc("/events", h.ListEvents)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) CreateCorrelation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req detectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.DetectionID == "" ||
		req.TraceID == "" ||
		req.Service == "" ||
		req.Category == "" {

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "detection_id, trace_id, service and category are required",
		})
		return
	}

	corr, isNew := h.svc.GroupDetection(service.DetectionInput{
		DetectionID: req.DetectionID,
		TraceID:     req.TraceID,
		Service:     req.Service,
		Category:    req.Category,
		OccurredAt:  time.Now().UTC(),
	})

	if isNew {
		h.ev.Publish(
			"correlation.completed",
			"correlation-service",
			corr.TraceID,
			corr.CorrelationID,
			map[string]any{
				"correlation_id": corr.CorrelationID,
				"trace_id":       corr.TraceID,
				"detection_ids":  corr.DetectionIDs,
				"service":        corr.Service,
				"category":       corr.Category,
				"rule_name":      corr.RuleName,
			},
		)
	}

	w.Header().Set("Content-Type", "application/json")
	if isNew {
		w.WriteHeader(http.StatusCreated)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if err := json.NewEncoder(w).Encode(corr); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ListCorrelations(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(h.svc.List()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(h.ev.List()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
