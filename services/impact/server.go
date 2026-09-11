package main

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/impact/handler"
	"github.com/medapati-cloud/medapati-cloud/services/impact/repository"
)

func startServer(port string, db *sql.DB, natsClient *nats.Client) {
	mux := http.NewServeMux()

	// Create repository using the PostgreSQL connection.
	impactRepo := repository.NewImpactRepository(db)

	// Health API
	mux.HandleFunc("/health", handler.HealthHandler)

	// Impact analysis API - saves result to PostgreSQL
	mux.HandleFunc(
		"/api/v1/impact/analyze",
		handler.AnalyzeImpactHandlerWithRepository(impactRepo),
	)

	// Get impact by ID - reads result from PostgreSQL
	mux.HandleFunc(
		"/api/v1/impact/",
		handler.GetImpactHandlerWithRepository(impactRepo),
	)

	slog.Info("Routes registered")
	slog.Info("GET /health")
	slog.Info("POST /api/v1/impact/analyze")
	slog.Info("GET /api/v1/impact/{id}")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}
