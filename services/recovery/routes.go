package main

import (
	"database/sql"
	"net/http"

	"github.com/nats-io/nats.go"

	"github.com/medapati-cloud/medapati-cloud/services/recovery/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
)

func SetupRoutes(
	service *services.RecoveryService,
	db *sql.DB,
	nc *nats.Conn,
) *http.ServeMux {

	mux := http.NewServeMux()

	healthHandler := handlers.NewHealthHandler(db, nc)

	mux.HandleFunc("GET /health", healthHandler.Health)

	recoveryHandler := handlers.NewRecoveryHandler(service)

	mux.HandleFunc("POST /recoveries", recoveryHandler.Start)
	mux.HandleFunc("GET /recoveries", recoveryHandler.List)
	mux.HandleFunc("GET /recoveries/{id}", recoveryHandler.Get)
	mux.HandleFunc("GET /recoveries/{id}/statements", recoveryHandler.Statements)
	mux.HandleFunc("GET /api/recovery/status", recoveryHandler.Status)

	return mux
}