package engine

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
)

func TestEvaluate_NoBreaches(t *testing.T) {
	telemetry := models.Telemetry{
		CPUusage:     10,
		MemoryUsage:  10,
		ErrorRate:    1,
		ResponseTime: 50,
	}

	events := Evaluate(telemetry)

	if len(events) != 0 {
		t.Fatalf("Evaluate() returned %d events for healthy telemetry, want 0: %+v", len(events), events)
	}
}

func TestEvaluate_AllBreaches(t *testing.T) {
	// Every field is deliberately over its default threshold (or false for Service).
	telemetry := models.Telemetry{
		CPUusage:     95,
		MemoryUsage:  95,
		ErrorRate:    10,
		ResponseTime: 500,
	}

	events := Evaluate(telemetry)

	if len(events) != 5 {
		t.Fatalf("Evaluate() returned %d events, want 5 (one per rule): %+v", len(events), events)
	}
}

func TestEvaluate_PartialBreach(t *testing.T) {
	// Matches the sample payload used by GET /evaluate in handlers.go:
	// CPU and ErrorRate and Latency breach, Memory and Service do not.
	telemetry := models.Telemetry{
		CPUusage:     85,
		MemoryUsage:  60,
		ErrorRate:    6,
		ResponseTime: 300,
	}

	events := Evaluate(telemetry)

	if len(events) != 3 {
		t.Fatalf("Evaluate() returned %d events, want 3 (CPU, ErrorRate, Latency): %+v", len(events), events)
	}

	payloads := map[string]bool{}
	for _, e := range events {
		if p, ok := e.Payload.(string); ok {
			payloads[p] = true
		}
	}
	for _, want := range []string{"CPU usage: 85", "Error rate: 6", "Latency: 300"} {
		if !payloads[want] {
			t.Errorf("expected an event with payload %q, events were: %+v", want, events)
		}
	}
}

func TestEvaluate_ZeroValueTelemetry(t *testing.T) {
	// Regression guard for the "missing fields decode to zero" gap: an empty/omitted
	// payload should not silently look identical to a fully healthy one once Service
	// defaults to false.
	var telemetry models.Telemetry // all zero values, Service defaults to false

	events := Evaluate(telemetry)

	if len(events) != 1 {
		t.Fatalf("Evaluate() on zero-value telemetry returned %d events, want exactly 1 (Service down, since Service defaults to false): %+v", len(events), events)
	}
	if events[0].Payload != "Service status: false" {
		t.Errorf("expected the single event to be the service-down check, got payload %v", events[0].Payload)
	}
}
