package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

var RecoveryService *services.RecoveryService // set from main.go

type StartRecoveryRequest struct {
	IncidentID string `json:"incidentId"`
	Service    string `json:"service"`
	Strategy   string `json:"strategy"`
}

func StartRecoveryHandler(w http.ResponseWriter, r *http.Request) {
	var req StartRecoveryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	recoveryID, err := RecoveryService.StartRecoveryManually(req.IncidentID, req.Service, req.Strategy)
	if err != nil {
		http.Error(w, `{"error":"failed to start recovery"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"message": "Recovery initiated", "recoveryId": recoveryID})
}

func RecoveryStatusHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/recovery/status/")
	rec, err := RecoveryService.Repo.GetByID(id)
	if err != nil {
		http.Error(w, `{"error":"recovery not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rec)
}

func RecoveryHistoryHandler(w http.ResponseWriter, r *http.Request) {
	history, err := RecoveryService.Repo.GetHistory()
	if err != nil {
		http.Error(w, `{"error":"failed to fetch history"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}