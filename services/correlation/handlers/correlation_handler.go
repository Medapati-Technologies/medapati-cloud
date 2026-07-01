package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)

func CreateCorrelation(w http.ResponseWriter, r *http.Request) {

	var event events.CorrelationEvent

	err := json.NewDecoder(r.Body).Decode(&event)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result := service.Process(event)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}