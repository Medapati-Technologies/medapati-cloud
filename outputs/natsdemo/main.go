package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	events "github.com/medapati-cloud/medapati-cloud/pkg/events"
	natsclient "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

type recoveryPayload struct {
	RecoveryID  string `json:"recoveryId"`
	IncidentID  string `json:"incidentId"`
	TraceID     string `json:"traceId"`
	Target      string `json:"target"`
	Status      string `json:"status"`
	WorkflowID  string `json:"workflowId,omitempty"`
	InitiatedBy string `json:"initiatedBy,omitempty"`
}

func main() {
	url := os.Getenv("NATS_URL")
	if url == "" {
		url = "nats://localhost:4222"
	}

	sub, err := natsclient.Connect(url)
	if err != nil {
		fmt.Println("connect failed:", err)
		os.Exit(1)
	}
	defer sub.Close()

	got := make(chan events.Event, 4)
	if err := sub.Subscribe(events.SubjectValidationCompleted, func(e events.Event) {
		got <- e
	}); err != nil {
		fmt.Println("subscribe failed:", err)
		os.Exit(1)
	}
	fmt.Println("LISTENING ON:", events.SubjectValidationCompleted)
	time.Sleep(300 * time.Millisecond)

	target := os.Getenv("DEMO_SERVICE")
	if target == "" {
		target = "payments"
	}
	status := os.Getenv("DEMO_STATUS")
	if status == "" {
		status = "completed"
	}
	traceID := "trace-" + time.Now().UTC().Format("20060102T150405")

	evt, err := events.New(
		events.EventTypeRecoveryCompleted,
		"recovery-service",
		traceID,
		"",
		recoveryPayload{
			RecoveryID:  "rec-demo-" + time.Now().UTC().Format("150405"),
			IncidentID:  "inc-demo-1",
			TraceID:     traceID,
			Target:      target,
			Status:      status,
			InitiatedBy: "nats-demo",
		},
	)
	if err != nil {
		fmt.Println("build event failed:", err)
		os.Exit(1)
	}

	if err := sub.Publish(events.SubjectRecoveryCompleted, evt); err != nil {
		fmt.Println("publish failed:", err)
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(evt, "", "  ")
	fmt.Println("\n=== SENT on " + events.SubjectRecoveryCompleted + " ===")
	fmt.Println(string(out))

	select {
	case e := <-got:
		out, _ := json.MarshalIndent(e, "", "  ")
		fmt.Println("\n=== RECEIVED on " + events.SubjectValidationCompleted + " ===")
		fmt.Println(string(out))
		fmt.Println("\nTraceID sent:     ", traceID)
		fmt.Println("TraceID received: ", e.TraceID)
		fmt.Println("Propagated unchanged:", traceID == e.TraceID)
		fmt.Println("CorrelationID (must be empty):", fmt.Sprintf("%q", e.CorrelationID))
	case <-time.After(10 * time.Second):
		fmt.Println("\nNothing published within 10s — is validation running and subscribed?")
		os.Exit(1)
	}
}
