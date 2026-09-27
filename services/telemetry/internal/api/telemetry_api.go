package api

import (
	"encoding/json"
	"net/http"
	"strings"

	pkghttp "github.com/medapati-cloud/medapati-cloud/pkg/http"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/repository"
)

type TelemetryAPI struct {
	repo *repository.TelemetryRepository
}

func NewTelemetryAPI(repo *repository.TelemetryRepository) *TelemetryAPI {
	return &TelemetryAPI{
		repo: repo,
	}
}
func (api *TelemetryAPI) GetAllTelemetry(
	w http.ResponseWriter,
	r *http.Request,
) {
	evts, err := api.repo.GetAllTelemetry()
	if err != nil {
		pkghttp.Error(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	pkghttp.JSON(
		w,
		http.StatusOK,
		"telemetry fetched",
		evts,
	)
}

func (api *TelemetryAPI) CreateTelemetry(
	w http.ResponseWriter,
	r *http.Request,
) {
	var event models.TelemetryEvent

	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		pkghttp.Error(
			w,
			http.StatusBadRequest,
			"Invalid JSON",
		)
		return
	}

	if err := api.repo.InsertTelemetry(&event); err != nil {
		pkghttp.Error(
			w,
			http.StatusInternalServerError,
			"Failed to insert telemetry",
		)
		return
	}

	pkghttp.JSON(
		w,
		http.StatusCreated,
		"Telemetry inserted successfully",
		nil,
	)
}
func (api *TelemetryAPI) GetTelemetryByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := strings.TrimPrefix(r.URL.Path, "/telemetry/")

	event, err := api.repo.GetTelemetryByID(id)
	if err != nil {
		pkghttp.Error(
			w,
			http.StatusNotFound,
			"Telemetry not found",
		)
		return
	}

	pkghttp.JSON(
		w,
		http.StatusOK,
		"telemetry found",
		event,
	)
}

func (api *TelemetryAPI) GetTelemetryByTime(
	w http.ResponseWriter,
	r *http.Request,
) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")

	if start == "" || end == "" {
		pkghttp.Error(
			w,
			http.StatusBadRequest,
			"Both start and end parameters are required",
		)
		return
	}

	eventsList, err := api.repo.GetTelemetryByTime(start, end)
	if err != nil {
		pkghttp.Error(
			w,
			http.StatusInternalServerError,
			"Failed to fetch telemetry",
		)
		return
	}

	pkghttp.JSON(
		w,
		http.StatusOK,
		"telemetry time range fetched",
		eventsList,
	)
}

// GetAllLogs retrieves all logs.
// GetAllLogs retrieves all logs.
func (api *TelemetryAPI) GetAllLogs(
	w http.ResponseWriter,
	r *http.Request,
) {
	logs, err := api.repo.GetAllLogs()
	if err != nil {
		pkghttp.Error(
			w,
			http.StatusInternalServerError,
			"Failed to fetch logs",
		)
		return
	}

	pkghttp.JSON(
		w,
		http.StatusOK,
		"logs fetched",
		logs,
	)
}

// GetAllInvalidTelemetry retrieves all invalid telemetry records.
func (api *TelemetryAPI) GetAllInvalidTelemetry(
	w http.ResponseWriter,
	r *http.Request,
) {
	events, err := api.repo.GetAllInvalidTelemetry()
	if err != nil {
		pkghttp.Error(
			w,
			http.StatusInternalServerError,
			"Failed to fetch invalid telemetry",
		)
		return
	}

	pkghttp.JSON(
		w,
		http.StatusOK,
		"invalid telemetry fetched",
		events,
	)
}
