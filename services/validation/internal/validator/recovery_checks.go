package validator

import (
	"fmt"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// runChecks evaluates only evidence in RecoveryCompleted. A passed result
// confirms the recovery report; client health needs separate evidence.
func runChecks(payload models.RecoveryPayload, envelopeTraceID string) []models.CheckResult {
	recoveryID := strings.TrimSpace(payload.RecoveryID)
	incidentID := strings.TrimSpace(payload.IncidentID)
	serviceName := strings.TrimSpace(payload.ServiceName)
	traceID := strings.TrimSpace(payload.TraceID)

	checks := []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: recoveryID != "", Message: "recoveryId present"},
		{Name: "payload-complete", Passed: incidentID != "" && serviceName != "", Message: "incidentId and serviceName present"},
		{Name: "trace-propagated", Passed: traceID != "" && traceID == envelopeTraceID, Message: "payload traceId matches event traceId"},
		{Name: "recovery-outcome", Passed: payload.Status == "completed", Message: fmt.Sprintf("recovery reported %q", payload.Status)},
	}
	if recoveryID == "" {
		checks[0].Message = "recoveryId is required"
	}
	if !checks[1].Passed {
		checks[1].Message = "incidentId and serviceName are required"
	}
	if !checks[2].Passed {
		checks[2].Message = "payload traceId must match the event traceId"
	}
	if payload.Status == "failed" && payload.Error != "" {
		checks[3].Message += ": " + payload.Error
	}
	return checks
}
