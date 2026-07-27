package main

import (
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/handlers"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handlers.HealthHandler)
	mux.HandleFunc("/recovery/start", handlers.StartRecoveryHandler)
	mux.HandleFunc("/recovery/status/", handlers.RecoveryStatusHandler)
	mux.HandleFunc("/recovery/history", handlers.RecoveryHistoryHandler)

	return mux
}