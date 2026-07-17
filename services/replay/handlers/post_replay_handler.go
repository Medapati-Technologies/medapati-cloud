package handlers

import (
	"encoding/json"
	"net/http"
)
type ReplayRequest struct {
	IncidentID string `json:"incidentId"`
}
func PostReplayHandler(w http.ResponseWriter, r *http.Request) {
	var request ReplayRequest

err := json.NewDecoder(r.Body).Decode(&request)
if err != nil {
	http.Error(w, "Invalid request body", http.StatusBadRequest)
	return
}
if request.IncidentID == "" {
	http.Error(w, "incidentId is required", http.StatusBadRequest)
	return
}
response := map[string]any{
	"status":     "success",
	"message":    "POST Replay Handler is Working",
	"incidentId": request.IncidentID,
}

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(response)

}