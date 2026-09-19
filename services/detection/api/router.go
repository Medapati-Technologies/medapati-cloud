package api

import (
	"net/http"

	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", HealthHandler)
	mux.HandleFunc("/evaluate", EvaluateHandler(db))
	mux.HandleFunc("/events/latest", LatestEventsHandler(db))
	return mux
}
