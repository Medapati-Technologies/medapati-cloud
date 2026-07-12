package http

import (
	"encoding/json"
	"log"
	stdhttp "net/http"
)

// ErrorResponse represents a standard API error response.
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

// Error sends a standardized JSON error response.
func Error(w stdhttp.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := ErrorResponse{
		Success: false,
		Error:   message,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode error response: %v", err)
	}
}
