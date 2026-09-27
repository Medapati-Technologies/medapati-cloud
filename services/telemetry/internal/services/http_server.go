package services

import (
	"log/slog"
	"net/http"
)

func StartHTTPServer(port string, handler http.Handler) error {
	slog.Info("telemetry service running", "port", port)

	return http.ListenAndServe(":"+port, handler)
}
