package main

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/replay/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/replay/repository"
	"github.com/medapati-cloud/medapati-cloud/services/replay/service"
	"github.com/nats-io/nats.go"
)

type replayRequest struct {
	EventType     string          `json:"event_type"`
	Source        string          `json:"source"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	Payload       json.RawMessage `json:"payload,omitempty"`
}

type replayServer struct {
	db      *sql.DB
	nc      *nats.Conn
	subject string
	name    string
}

func startServer(port string, db *sql.DB, nc *nats.Conn, subject, name string) {
	server := &replayServer{db: db, nc: nc, subject: subject, name: name}
	replaySvc := service.NewReplayService(repository.NewDummyReplayRepository())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", server.healthHandler)
	mux.HandleFunc("POST /replay", server.replayHandler)
	mux.HandleFunc("GET /replay/{traceID}", handlers.NewGetReplayHandler(replaySvc))

	slog.Info("server starting", "port", port, "subject", subject)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("server stopped", "error", err)
	}
}

func (s *replayServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{
		"service": s.name,
		"db":      "ok",
		"nats":    "ok",
	}

	if err := s.db.PingContext(r.Context()); err != nil {
		status["db"] = "error"
		writeJSON(w, http.StatusServiceUnavailable, status)
		return
	}
	if s.nc == nil || !s.nc.IsConnected() {
		status["nats"] = "error"
		writeJSON(w, http.StatusServiceUnavailable, status)
		return
	}

	writeJSON(w, http.StatusOK, status)
}

func (s *replayServer) replayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var request replayRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if request.EventType == "" || request.Source == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "event_type and source are required"})
		return
	}

	event, err := events.NewEvent(request.EventType, request.Source, request.CorrelationID, request.Payload)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	message, err := event.Marshal()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if err := s.nc.Publish(s.subject, message); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	if err := s.nc.Flush(); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusAccepted, event)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
