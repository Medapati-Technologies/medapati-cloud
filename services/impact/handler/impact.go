package handler

import (
	"encoding/json"
	"net/http"
)

func ImpactHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"affected_services": []string{},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
