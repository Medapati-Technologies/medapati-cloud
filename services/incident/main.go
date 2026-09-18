package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	pkgEvents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	pkgNATS "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

type incidentStateRequest struct {
	NewState string `json:"newState"`
}

type incidentCreatedPayload struct {
	IncidentID string `json:"incidentId"`
	Service    string `json:"service"`
	State      string `json:"state"`
	CreatedAt  string `json:"createdAt"`
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "publisher" {
		if err := publishIncidentCreatedEvent(); err != nil {
			log.Fatalf("incident publisher failed: %v", err)
		}
		return
	}

	port := getEnv("PORT", "8005")
	log.Printf("Starting Incident Service on port %s", port)

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/v1/incidents/", incidentStateHandler)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"incident-service"}`))
}

func incidentStateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	trimmed := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) < 5 || parts[0] != "api" || parts[1] != "v1" || parts[2] != "incidents" || parts[4] != "state" {
		http.Error(w, "invalid incident state route", http.StatusBadRequest)
		return
	}

	incidentID := parts[3]
	var request incidentStateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if request.NewState == "" {
		http.Error(w, "newState is required", http.StatusBadRequest)
		return
	}

	response := map[string]any{
		"incidentId": incidentID,
		"newState":   request.NewState,
		"status":     "ok",
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode state response: %v", err)
	}
	log.Printf("Incident state updated: incidentId=%s newState=%s", incidentID, request.NewState)
}

func publishIncidentCreatedEvent() error {
	serviceName, err := readConfiguredServiceName()
	if err != nil {
		return err
	}
	incidentID := getEnv("INCIDENT_ID", "INC-LOCAL-001")
	natsURL := getEnv("NATS_URL", "nats://localhost:4222")
	createdAt := time.Now().UTC().Format(time.RFC3339)
	payload := incidentCreatedPayload{
		IncidentID: incidentID,
		Service:    serviceName,
		State:      "OPEN",
		CreatedAt:  createdAt,
	}

	event, err := pkgEvents.New(
		pkgEvents.EventTypeIncidentCreated,
		"Incident Service",
		pkgEvents.NewTraceID(),
		"",
		payload,
	)
	if err != nil {
		return fmt.Errorf("create incident.created event: %w", err)
	}

	natsClient, err := pkgNATS.Connect(natsURL)
	if err != nil {
		return fmt.Errorf("connect to NATS: %w", err)
	}
	defer natsClient.Close()

	if err := natsClient.Publish(pkgEvents.SubjectIncidentCreated, event); err != nil {
		return fmt.Errorf("publish incident.created: %w", err)
	}

	log.Printf("Incident event published: subject=%s eventType=%s traceId=%s incidentId=%s service=%s", pkgEvents.SubjectIncidentCreated, event.EventType, event.TraceID, incidentID, serviceName)
	return nil
}

func readConfiguredServiceName() (string, error) {
	for _, candidate := range []string{
		os.Getenv("INCIDENT_AFFECTED_SERVICE"),
		os.Getenv("SERVICE_NAME"),
		"services/incident/config/affected_service.txt",
		"./config/affected_service.txt",
		path.Join("/app", "services", "incident", "config", "affected_service.txt"),
	} {
		if candidate == "" {
			continue
		}
		data, err := os.ReadFile(candidate)
		if err == nil {
			serviceName := strings.TrimSpace(string(data))
			if serviceName != "" {
				return serviceName, nil
			}
		}
		if strings.TrimSpace(candidate) != "" {
			return strings.TrimSpace(candidate), nil
		}
	}
	return "payment-service", nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
