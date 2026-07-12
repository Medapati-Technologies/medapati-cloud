package http

import (
	"encoding/json"
	stdhttp "net/http"
)

// Response represents a standard successful API response.
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// JSON sends a standardized JSON success response.
func JSON(w stdhttp.ResponseWriter, statusCode int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Success: true,
		Message: message,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		stdhttp.Error(
			w,
			"failed to encode response",
			stdhttp.StatusInternalServerError,
		)
	}
}
