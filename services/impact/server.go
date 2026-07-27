package main

import (
	"log/slog"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/impact/handler"
)

func startServer(port string) {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("/affected-services", handler.ImpactHandler)

	slog.Info("Routes registered")
	slog.Info("GET /health")
	slog.Info("POST /affected-services")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}
