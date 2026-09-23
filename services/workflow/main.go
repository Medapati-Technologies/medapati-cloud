package main

import (
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/nats-io/nats.go"
)

func main() {
	port := getEnv("PORT", "8007")
	natsURL := getEnv("NATS_URL", "nats://localhost:4222")

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("workflow: failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "workflow-service", "nats": "connected"})
	})
	mux.HandleFunc("POST /trigger", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		if payload["workflowId"] == nil || payload["incidentId"] == nil {
			http.Error(w, "workflowId and incidentId are required", http.StatusBadRequest)
			return
		}
		event, err := sharedevents.New(
			sharedevents.EventTypeWorkflowStarted,
			"workflow-service",
			sharedevents.NewTraceID(),
			"",
			payload,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		msg, err := event.Marshal()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := nc.Publish(sharedevents.SubjectWorkflowSelected, msg); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		_ = nc.Flush()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(event)
	})

	slog.Info("workflow-service listening", "port", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("workflow: http server stopped: %v", err)
	}
	_ = time.Second
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
