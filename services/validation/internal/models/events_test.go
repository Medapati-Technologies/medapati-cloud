package models

import (
	"encoding/json"
	"testing"
)

func TestValidationPayloadUsesValidationStatus(t *testing.T) {
	data, err := json.Marshal(ValidationPayload{ValidationStatus: "success"})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["validationStatus"]; !ok {
		t.Errorf("event payload missing validationStatus: %s", data)
	}
	if string(payload["validationStatus"]) != `"success"` {
		t.Errorf("event payload has wrong verdict: %s", data)
	}
	if _, ok := payload["status"]; ok {
		t.Errorf("event payload still exposes ambiguous status: %s", data)
	}
}

func TestRecoveryPayloadReadsTarget(t *testing.T) {
	var payload RecoveryPayload
	err := json.Unmarshal([]byte(`{"recoveryId":"rec-1","incidentId":"inc-1","traceId":"trace-1","target":"payments","status":"completed"}`), &payload)
	if err != nil {
		t.Fatal(err)
	}
	if payload.Target != "payments" {
		t.Fatalf("expected Recovery target, got %+v", payload)
	}
}

func TestRecoveryPayloadDoesNotReadServiceName(t *testing.T) {
	var payload RecoveryPayload
	if err := json.Unmarshal([]byte(`{"serviceName":"payments"}`), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Target != "" {
		t.Fatalf("serviceName must not stand in for Recovery target: %+v", payload)
	}
}
