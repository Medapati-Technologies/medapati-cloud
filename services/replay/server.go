package main

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/replay/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/replay/models"
	"github.com/medapati-cloud/medapati-cloud/services/replay/service"
	"github.com/nats-io/nats.go"
)

type replayServer struct {
	db      *sql.DB
	nc      *nats.Conn
	subject string
	name    string
}

type replayService interface {
	GetReplayTimeline(traceID string) (*models.ReplayTimeline, error)
	ListTraceIDs() ([]string, error)
}

func startServer(port string, db *sql.DB, nc *nats.Conn, subject, name string, replaySvc *service.ReplayService) {
	server := &replayServer{db: db, nc: nc, subject: subject, name: name}
	mux := newReplayMux(server, replaySvc)

	slog.Info("server starting", "port", port, "subject", subject)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("server stopped", "error", err)
	}
}

func newReplayMux(server *replayServer, replaySvc replayService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", server.healthHandler)
	mux.HandleFunc("GET /replay/all", handlers.NewListTraceIDsHandler(replaySvc))
	mux.HandleFunc("GET /replay/{traceID}", handlers.NewGetReplayHandler(replaySvc))
	return mux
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

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
