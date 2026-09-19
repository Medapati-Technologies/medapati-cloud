package validator

import (
	"strings"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

const envTrace = "trace-1"

func goodPayload() models.RecoveryPayload {
	return models.RecoveryPayload{
		RecoveryID:  "rec-1",
		IncidentID:  "inc-1",
		ServiceName: "payments",
		TraceID:     envTrace,
		Status:      "completed",
	}
}

func checkByName(t *testing.T, checks []models.CheckResult, name string) models.CheckResult {
	t.Helper()
	for _, c := range checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("check %q not found in %+v", name, checks)
	return models.CheckResult{}
}

func TestRunChecks_AllPassOnAGoodPayload(t *testing.T) {
	checks := runChecks(goodPayload(), envTrace)

	if len(checks) != 4 {
		t.Fatalf("expected 4 checks, got %d", len(checks))
	}
	for _, c := range checks {
		if !c.Passed {
			t.Errorf("%s should pass: %s", c.Name, c.Message)
		}
	}
}

func TestRunChecks_RecoveryAcknowledgedFailsWithoutRecoveryID(t *testing.T) {
	p := goodPayload()
	p.RecoveryID = ""

	if c := checkByName(t, runChecks(p, envTrace), "recovery-acknowledged"); c.Passed {
		t.Error("a payload with no recoveryId must fail")
	}
}

func TestRunChecks_PayloadCompleteFailsOnEitherMissingField(t *testing.T) {
	for name, mutate := range map[string]func(*models.RecoveryPayload){
		"no incidentId":  func(p *models.RecoveryPayload) { p.IncidentID = "" },
		"no serviceName": func(p *models.RecoveryPayload) { p.ServiceName = "" },
	} {
		t.Run(name, func(t *testing.T) {
			p := goodPayload()
			mutate(&p)
			if c := checkByName(t, runChecks(p, envTrace), "payload-complete"); c.Passed {
				t.Error("expected payload-complete to fail")
			}
		})
	}
}

func TestRunChecks_TraceMustMatchTheEnvelope(t *testing.T) {
	p := goodPayload()
	p.TraceID = "trace-something-else"

	if c := checkByName(t, runChecks(p, envTrace), "trace-propagated"); c.Passed {
		t.Error("a payload traceId that differs from the envelope must fail")
	}
}

func TestRunChecks_TraceFailsWhenPayloadTraceIsEmpty(t *testing.T) {
	p := goodPayload()
	p.TraceID = ""

	if c := checkByName(t, runChecks(p, envTrace), "trace-propagated"); c.Passed {
		t.Error("an empty payload traceId must fail")
	}
}

func TestRunChecks_OutcomeFailsWhenRecoveryReportsFailed(t *testing.T) {
	p := goodPayload()
	p.Status = "failed"
	p.Error = "executor unavailable"

	c := checkByName(t, runChecks(p, envTrace), "recovery-outcome")
	if c.Passed {
		t.Fatal("a failed recovery must fail validation")
	}
	if !strings.Contains(c.Message, "executor unavailable") {
		t.Errorf("the reported error should survive into the check message, got %q", c.Message)
	}
}

func TestRunChecks_OutcomeFailsWhenStatusIsMissing(t *testing.T) {
	p := goodPayload()
	p.Status = ""

	if c := checkByName(t, runChecks(p, envTrace), "recovery-outcome"); c.Passed {
		t.Error("a payload with no status must fail")
	}
}

func TestRunChecks_TrimsWhitespaceOnlyFields(t *testing.T) {
	p := goodPayload()
	p.ServiceName = "   "

	if c := checkByName(t, runChecks(p, envTrace), "payload-complete"); c.Passed {
		t.Error("a whitespace-only serviceName is not a serviceName")
	}
}
