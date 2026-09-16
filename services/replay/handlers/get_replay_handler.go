package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
	"github.com/medapati-cloud/medapati-cloud/services/replay/service"
)

type replayService interface {
	GetReplayTimeline(traceID string) (*models.ReplayTimeline, error)
	ListTraceIDs() ([]string, error)
}

// NewGetReplayHandler returns an http.HandlerFunc that reads the trace ID
// from the request path, asks the Replay Service for the timeline, and
// marshals the result as JSON. It contains no business logic of its own.
func NewGetReplayHandler(svc replayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		traceID := r.PathValue("traceID")
		slog.Info("replay request received", "trace_id", traceID, "component", "handler", "method", "GetReplay", "status", "started")

		timeline, err := svc.GetReplayTimeline(traceID)
		if err != nil {
			slog.Error("replay request failed", "trace_id", traceID, "component", "handler", "method", "GetReplay", "status", "failed", "error", err)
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
		if err := json.NewEncoder(w).Encode(timeline); err != nil {
			slog.Error("replay request failed", "trace_id", traceID, "component", "handler", "method", "GetReplay", "status", "failed", "error", err)
			return
		}
		slog.Info("replay request completed", "trace_id", traceID, "component", "handler", "method", "GetReplay", "status", "succeeded")
	}
}

func NewListTraceIDsHandler(svc replayService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("replay request received", "component", "handler", "method", "ListTraceIDs", "status", "started")

		traceIDs, err := svc.ListTraceIDs()
		if err != nil {
			slog.Error("replay request failed", "component", "handler", "method", "ListTraceIDs", "status", "failed", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if traceIDs == nil {
			traceIDs = []string{}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(struct {
			TraceIDs []string `json:"trace_ids"`
		}{TraceIDs: traceIDs}); err != nil {
			slog.Error("replay request failed", "component", "handler", "method", "ListTraceIDs", "status", "failed", "error", err)
			return
		}
		slog.Info("replay request completed", "component", "handler", "method", "ListTraceIDs", "status", "succeeded")
	}
}
