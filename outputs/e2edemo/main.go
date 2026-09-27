package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	events "github.com/medapati-cloud/medapati-cloud/pkg/events"
	natsclient "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

type workflowStartedPayload struct {
	WorkflowID  string `json:"workflowId"`
	IncidentID  string `json:"incidentId"`
	ServiceName string `json:"serviceName"`
}

func main() {
	url := os.Getenv("NATS_URL")
	if url == "" {
		url = "nats://localhost:4222"
	}

	c, err := natsclient.Connect(url)
	if err != nil {
		fmt.Println("connect failed:", err)
		os.Exit(1)
	}
	defer c.Close()

	recoveries := make(chan events.Event, 8)
	validations := make(chan events.Event, 8)

	if err := c.Subscribe(events.SubjectRecoveryCompleted, func(e events.Event) { recoveries <- e }); err != nil {
		fmt.Println("subscribe recovery failed:", err)
		os.Exit(1)
	}
	if err := c.Subscribe(events.SubjectValidationCompleted, func(e events.Event) { validations <- e }); err != nil {
		fmt.Println("subscribe validation failed:", err)
		os.Exit(1)
	}
	time.Sleep(300 * time.Millisecond)

	serviceName := os.Getenv("DEMO_SERVICE")
	if serviceName == "" {
		serviceName = "payments"
	}
	stamp := time.Now().UTC().Format("150405")
	traceID := "trace-e2e-" + stamp

	evt, err := events.New(
		events.EventTypeWorkflowStarted,
		"workflow-service",
		traceID,
		"",
		workflowStartedPayload{
			WorkflowID:  "wf-e2e-" + stamp,
			IncidentID:  "inc-e2e-" + stamp,
			ServiceName: serviceName,
		},
	)
	if err != nil {
		fmt.Println("build event failed:", err)
		os.Exit(1)
	}

	if err := c.Publish(events.SubjectWorkflowSelected, evt); err != nil {
		fmt.Println("publish failed:", err)
		os.Exit(1)
	}
	show("STEP 1 - SENT on "+events.SubjectWorkflowSelected, evt)

	deadline := time.After(20 * time.Second)
	var sawRecovery, sawValidation bool

	for !sawValidation {
		select {
		case e := <-recoveries:
			show("STEP 2 - recovery-service published on "+events.SubjectRecoveryCompleted+" ("+e.EventType+")", e)
			if e.EventType == events.EventTypeRecoveryCompleted {
				sawRecovery = true
			}
		case e := <-validations:
			show("STEP 3 - validation-service published on "+events.SubjectValidationCompleted, e)
			sawValidation = true
			fmt.Println("\n--- CHAIN CHECK ---")
			fmt.Println("TraceID sent            :", traceID)
			fmt.Println("TraceID at validation   :", e.TraceID)
			fmt.Println("Propagated unchanged    :", traceID == e.TraceID)
			fmt.Printf("CorrelationID (empty ok): %q\n", e.CorrelationID)
		case <-deadline:
			fmt.Println("\nTIMED OUT.")
			fmt.Println("  recovery.completed seen :", sawRecovery)
			fmt.Println("  validation.completed    :", sawValidation)
			os.Exit(1)
		}
	}
}

func show(title string, e events.Event) {
	out, _ := json.MarshalIndent(e, "", "  ")
	fmt.Println("\n=== " + title + " ===")
	fmt.Println(string(out))
}
