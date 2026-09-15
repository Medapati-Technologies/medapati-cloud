package validator

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

func TestServiceHealthValidation_FailsWhenAnyCheckFails(t *testing.T) {
	checks := []models.CheckResult{
		{Name: "health", Passed: true},
		{Name: "database", Passed: false, Message: "connection refused"},
	}

	if ServiceHealthValidation(checks) {
		t.Error("expected health validation to FAIL when a check failed")
	}
}

func TestVerifyRecoveryOutcome_FailsWhenAnyCheckFails(t *testing.T) {
	checks := []models.CheckResult{
		{Name: "health", Passed: true},
		{Name: "endpoint", Passed: false},
	}

	if got := VerifyRecoveryOutcome(checks); got != models.StatusFailed {
		t.Errorf("expected %v, got %v", models.StatusFailed, got)
	}
}

func TestOutcome_EmptyChecksCurrentlyPasses(t *testing.T) {
	if got := VerifyRecoveryOutcome(nil); got != models.StatusPassed {
		t.Errorf("behaviour changed: empty checks now yields %v", got)
	}
}

func TestValidateTelemetry_FailsIfAnySignalBad(t *testing.T) {
	cases := map[string]Telemetry{
		"metrics down": {MetricsOK: false, LogsOK: true, AlertsOK: true},
		"logs down":    {MetricsOK: true, LogsOK: false, AlertsOK: true},
		"alerts down":  {MetricsOK: true, LogsOK: true, AlertsOK: false},
		"all down":     {},
	}

	for name, tel := range cases {
		if ValidateTelemetry(tel) {
			t.Errorf("%s: expected telemetry validation to FAIL", name)
		}
	}
}

func TestEvaluateValidation_FailsOnBadHealth(t *testing.T) {
	checks := []models.CheckResult{{Name: "health", Passed: false}}
	good := Telemetry{MetricsOK: true, LogsOK: true, AlertsOK: true}

	if got := EvaluateValidation(checks, good); got != models.StatusFailed {
		t.Errorf("expected %v, got %v", models.StatusFailed, got)
	}
}

func TestEvaluateValidation_FailsOnBadTelemetry(t *testing.T) {
	checks := []models.CheckResult{{Name: "health", Passed: true}}
	bad := Telemetry{MetricsOK: true, LogsOK: false, AlertsOK: true}

	if got := EvaluateValidation(checks, bad); got != models.StatusFailed {
		t.Errorf("expected %v, got %v", models.StatusFailed, got)
	}
}

func TestEvaluateValidation_PassesOnlyWhenBothPass(t *testing.T) {
	checks := []models.CheckResult{{Name: "health", Passed: true}}
	good := Telemetry{MetricsOK: true, LogsOK: true, AlertsOK: true}

	if got := EvaluateValidation(checks, good); got != models.StatusPassed {
		t.Errorf("expected %v, got %v", models.StatusPassed, got)
	}
}
