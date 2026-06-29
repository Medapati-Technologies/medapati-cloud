package correlation

import (
	"encoding/json"
	"net/http"
)

func CreateCorrelation(w http.ResponseWriter, r *http.Request) {

	var event Event

	err := json.NewDecoder(r.Body).Decode(&event)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result := CorrelateEvent(event)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func GetCorrelations(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Correlations)
}