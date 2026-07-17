package handlers

import (
	"encoding/json"
	"net/http"
)

func GetReplayHandler(w http.ResponseWriter, r *http.Request) {
	incidentID := r.PathValue("incidentId")
	if incidentID == "" {
	http.Error(w, "incidentId is required", http.StatusBadRequest)
	return
}
response := map[string]any{
	"status":     "success",
	"message":    "GET Replay Handler is Working",
	"incidentId": incidentID,
}

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(response)

}