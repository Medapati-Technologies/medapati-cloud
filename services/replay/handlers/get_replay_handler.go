package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/replay/service"
)

// NewGetReplayHandler returns an http.HandlerFunc that reads the trace ID
// from the request path, asks the Replay Service for the timeline, and
// marshals the result as JSON. It contains no business logic of its own.
func NewGetReplayHandler(svc *service.ReplayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		traceID := r.PathValue("traceID")

		timeline, err := svc.GetReplayTimeline(traceID)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrTraceIDRequired):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, service.ErrNoEventsFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(timeline)
	}
}
