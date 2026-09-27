package events

import (
	"encoding/json"
	"testing"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
)

func workflowEvent(
	t *testing.T,
	payload any,
) sharedevents.Event {

	t.Helper()

	event, err := sharedevents.New(
		sharedevents.EventTypeWorkflowStarted,
		"workflow-service",
		"trace-1",
		"corr-1",
		payload,
	)

	if err != nil {
		t.Fatalf("build event: %v", err)
	}

	return event
}

func TestDecodeWorkflowStarted_ReadsPayloadFields(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"workflowId": "wf-1",
			"incidentId": "inc-1",
			"action":     "restart_service",
			"target":     "payments",
		},
	)

	payload, err := DecodeWorkflowStarted(event)

	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if payload.WorkflowID != "wf-1" {
		t.Errorf(
			"workflowId not decoded: %q",
			payload.WorkflowID,
		)
	}

	if payload.IncidentID != "inc-1" {
		t.Errorf(
			"incidentId not decoded: %q",
			payload.IncidentID,
		)
	}

	if payload.Action != "restart_service" {
		t.Errorf(
			"action not decoded: %q",
			payload.Action,
		)
	}

	if payload.Target != "payments" {
		t.Errorf(
			"target not decoded: %q",
			payload.Target,
		)
	}
}

func TestDecodeWorkflowStarted_HandlesInterfacePayload(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]interface{}{
			"workflowId": "wf-1",
			"incidentId": "inc-1",
			"action":     "restart_service",
			"target":     "payments",
		},
	)

	payload, err := DecodeWorkflowStarted(event)

	if err != nil {
		t.Fatalf(
			"interface payload should decode: %v",
			err,
		)
	}

	if payload.WorkflowID != "wf-1" {
		t.Errorf(
			"wrong workflowId: %q",
			payload.WorkflowID,
		)
	}
}

func TestDecodeWorkflowStarted_ReadsStepsInOrder(
	t *testing.T,
) {
	event := workflowEvent(t, map[string]any{
		"workflowId": "wf-1",
		"incidentId": "inc-1",
		"action":     "restart_service",
		"target":     "payments",
		"steps": []any{
			map[string]any{"step": 2, "description": "Start payment service"},
			map[string]any{"step": 1, "description": "Stop payment service"},
		},
	})

	payload, err := DecodeWorkflowStarted(event)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	got := payload.StepDescriptions()

	if len(got) != 2 ||
		got[0] != "Stop payment service" ||
		got[1] != "Start payment service" {

		t.Errorf("steps not ordered by step number: %v", got)
	}
}

func TestDecodeWorkflowStarted_ReadsPlainStringSteps(
	t *testing.T,
) {
	event := workflowEvent(t, map[string]any{
		"workflowId": "wf-1",
		"incidentId": "inc-1",
		"action":     "restart_service",
		"target":     "payments",
		"steps":      []string{"Recovery completed", "Restart initiated"},
	})

	payload, err := DecodeWorkflowStarted(event)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	got := payload.StepDescriptions()

	if len(got) != 2 || got[0] != "Recovery completed" {
		t.Errorf("plain string steps not decoded: %v", got)
	}
}

func TestDecodeWorkflowStarted_RejectsMissingWorkflowID(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"incidentId": "inc-1",
			"action":     "restart_service",
			"target":     "payments",
		},
	)

	if _, err := DecodeWorkflowStarted(event); err == nil {
		t.Error("expected missing workflowId error")
	}
}

func TestDecodeWorkflowStarted_RejectsMissingIncidentID(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"workflowId": "wf-1",
			"action":     "restart_service",
			"target":     "payments",
		},
	)

	if _, err := DecodeWorkflowStarted(event); err == nil {
		t.Error("expected missing incidentId error")
	}
}

func TestDecodeWorkflowStarted_RejectsMissingAction(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"workflowId": "wf-1",
			"incidentId": "inc-1",
			"target":     "payments",
		},
	)

	if _, err := DecodeWorkflowStarted(event); err == nil {
		t.Error("expected missing action error")
	}
}

func TestDecodeWorkflowStarted_RejectsMissingTarget(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"workflowId": "wf-1",
			"incidentId": "inc-1",
			"action":     "restart_service",
		},
	)

	if _, err := DecodeWorkflowStarted(event); err == nil {
		t.Error("expected missing target error")
	}
}

func TestDecodeWorkflowStarted_RejectsWrongEventType(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"workflowId": "wf-1",
			"incidentId": "inc-1",
			"action":     "restart_service",
			"target":     "payments",
		},
	)

	event.EventType = sharedevents.EventTypeRecoveryCompleted

	if _, err := DecodeWorkflowStarted(event); err == nil {
		t.Error("non-WorkflowStarted event must be rejected")
	}
}

func TestDecodeWorkflowStarted_RejectsMalformedPayload(
	t *testing.T,
) {
	event := workflowEvent(
		t,
		map[string]string{
			"workflowId": "wf-1",
			"incidentId": "inc-1",
			"action":     "restart_service",
			"target":     "payments",
		},
	)

	event.Payload = json.RawMessage(`"not an object"`)

	if _, err := DecodeWorkflowStarted(event); err == nil {
		t.Error("malformed payload must be rejected")
	}
}