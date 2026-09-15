package validator

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

func TestServiceHealthValidation(t *testing.T) {
	checks := []models.CheckResult{
		{Name: "health", Passed: true},
		{Name: "database", Passed: true},
	}

	if !ServiceHealthValidation(checks) {
		t.Error("expected health validation to pass")
	}
}

func TestVerifyRecoveryOutcome(t *testing.T) {
	checks := []models.CheckResult{
		{Name: "health", Passed: true},
	}

	status := VerifyRecoveryOutcome(checks)

	if status != models.StatusPassed {
		t.Errorf("expected %v, got %v", models.StatusPassed, status)
	}
}

func TestValidateTelemetry(t *testing.T) {
	telemetry := Telemetry{
		MetricsOK: true,
		LogsOK:    true,
		AlertsOK:  true,
	}

	if !ValidateTelemetry(telemetry) {
		t.Error("expected telemetry validation to pass")
	}
}
