package events

import (
	"database/sql"
	"encoding/json"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"

	pkgEvents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	pkgNATS "github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"github.com/medapati-cloud/medapati-cloud/services/impact/repository"
)

func TestIncidentCreatedToImpactCalculated(t *testing.T) {

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		t.Fatal("DB_URL is not configured")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	t.Log("PostgreSQL connected successfully")

	repo := repository.NewImpactRepository(db)

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	natsClient, err := pkgNATS.Connect(natsURL)
	if err != nil {
		t.Fatalf("failed to connect to NATS: %v", err)
	}
	defer natsClient.Close()

	t.Log("NATS connected successfully")

	err = StartIncidentSubscriber(natsClient, repo)
	if err != nil {
		t.Fatalf("failed to start IncidentCreated subscriber: %v", err)
	}

	t.Log("IncidentCreated subscriber started")

	received := make(chan pkgEvents.Event, 1)

	err = natsClient.Subscribe(
		pkgEvents.SubjectImpactAssessed,
		func(event pkgEvents.Event) {

			var payload ImpactCalculatedPayload

			if err := json.Unmarshal(event.Payload, &payload); err != nil {
				return
			}

			if payload.IncidentID == "INC-NATS-TEST" {
				received <- event
			}
		},
	)

	if err != nil {
		t.Fatalf(
			"failed to subscribe to ImpactCalculated: %v",
			err,
		)
	}

	inputPayload := IncidentCreatedPayload{
		IncidentID:    "INC-NATS-TEST",
		FailedService: "User Service",
	}

	inputEvent, err := pkgEvents.New(
		pkgEvents.EventTypeIncidentCreated,
		"incident-service",
		"trace-nats-test",
		"",
		inputPayload,
	)

	if err != nil {
		t.Fatalf(
			"failed to create IncidentCreated event: %v",
			err,
		)
	}

	err = natsClient.Publish(
		pkgEvents.SubjectIncidentCreated,
		inputEvent,
	)

	if err != nil {
		t.Fatalf(
			"failed to publish IncidentCreated: %v",
			err,
		)
	}

	t.Log("IncidentCreated event published")

	select {

	case outputEvent := <-received:

		t.Log("ImpactCalculated event received")

		if outputEvent.EventType != pkgEvents.EventTypeImpactCalculated {
			t.Fatalf(
				"expected event type %s, got %s",
				pkgEvents.EventTypeImpactCalculated,
				outputEvent.EventType,
			)
		}

		if outputEvent.TraceID != inputEvent.TraceID {
			t.Fatalf(
				"TraceID was not propagated: expected %s, got %s",
				inputEvent.TraceID,
				outputEvent.TraceID,
			)
		}

		var outputPayload ImpactCalculatedPayload

		err := json.Unmarshal(
			outputEvent.Payload,
			&outputPayload,
		)

		if err != nil {
			t.Fatalf(
				"failed to decode ImpactCalculated payload: %v",
				err,
			)
		}

		if outputPayload.IncidentID != "INC-NATS-TEST" {
			t.Fatalf(
				"expected incidentId INC-NATS-TEST, got %s",
				outputPayload.IncidentID,
			)
		}

		if outputPayload.FailedService != "User Service" {
			t.Fatalf(
				"expected failedService User Service, got %s",
				outputPayload.FailedService,
			)
		}

		if len(outputPayload.AffectedServices) == 0 {
			t.Fatal("expected affectedServices, but received none")
		}

		if outputPayload.Severity == "" {
			t.Fatal("expected severity, but received empty value")
		}

		if outputPayload.Status == "" {
			t.Fatal("expected status, but received empty value")
		}

		t.Log("========================================")
		t.Log("NATS INTEGRATION TEST PASSED")
		t.Log("IncidentCreated -> Impact Service")
		t.Log("Impact Service -> ImpactCalculated")
		t.Log("TraceID propagated successfully")
		t.Log("Payload validated successfully")
		t.Log("========================================")

	case <-time.After(5 * time.Second):

		t.Fatal("timed out waiting for ImpactCalculated event")
	}
}
