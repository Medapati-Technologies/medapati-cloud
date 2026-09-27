package api

import (
	"database/sql"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/pkg/database"
	pkghttp "github.com/medapati-cloud/medapati-cloud/pkg/http"
)

func RegisterRoutes(
	db *sql.DB,
	telemetryAPI *TelemetryAPI,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Health API
	mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if err := database.HealthCheck(db); err != nil {
			pkghttp.Error(
				w,
				http.StatusServiceUnavailable,
				"database down",
			)
			return
		}

		pkghttp.JSON(
			w,
			http.StatusOK,
			"telemetry-service healthy",
			map[string]string{
				"status": "ok",
			},
		)
	})

	// GET /telemetry
	mux.HandleFunc(
		"GET /telemetry",
		telemetryAPI.GetAllTelemetry,
	)

	// POST /telemetry
	mux.HandleFunc(
		"POST /telemetry",
		telemetryAPI.CreateTelemetry,
	)

	// GET /telemetry/{eventID}
	mux.HandleFunc(
		"GET /telemetry/",
		telemetryAPI.GetTelemetryByID,
	)

	// GET /telemetry/time
	mux.HandleFunc(
		"GET /telemetry/time",
		telemetryAPI.GetTelemetryByTime,
	)

	// GET /logs
	mux.HandleFunc(
		"GET /logs",
		telemetryAPI.GetAllLogs,
	)
	// GET /invalid_telemetry
	mux.HandleFunc(
		"GET /invalid_telemetry",
		telemetryAPI.GetAllInvalidTelemetry,
	)

	return mux
}
