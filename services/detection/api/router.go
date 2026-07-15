package api

import "net/http"

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", HealthHandler)
	mux.HandleFunc("/evaluate", EvaluateHandler)
	mux.HandleFunc("/events/latest", LatestEventsHandler)
	return mux
}
