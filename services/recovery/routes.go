package main

import (
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

func SetupRoutes(service *services.RecoveryService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.Health)

	recoveryHandler := handlers.NewRecoveryHandler(service)
	mux.HandleFunc("POST /recovery/start", recoveryHandler.Start)
	mux.HandleFunc("GET /recovery/status/{id}", recoveryHandler.Status)
	mux.HandleFunc("GET /recovery/history", recoveryHandler.History)

	return mux
}
