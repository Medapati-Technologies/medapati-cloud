package validator

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

func TestVerifyRecoveryOutcome_PassesWhenEveryCheckPasses(t *testing.T) {
	checks := []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: true},
		{Name: "payload-complete", Passed: true},
	}

	if got := VerifyRecoveryOutcome(checks); got != models.StatusPassed {
		t.Errorf("expected %v, got %v", models.StatusPassed, got)
	}
}

func TestVerifyRecoveryOutcome_FailsWhenAnyCheckFails(t *testing.T) {
	checks := []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: true},
		{Name: "recovery-outcome", Passed: false},
	}

	if got := VerifyRecoveryOutcome(checks); got != models.StatusFailed {
		t.Errorf("expected %v, got %v", models.StatusFailed, got)
	}
}

func TestVerifyRecoveryOutcome_EmptyChecksFails(t *testing.T) {
	if got := VerifyRecoveryOutcome(nil); got != models.StatusFailed {
		t.Errorf("no checks means nothing was verified, expected %v, got %v", models.StatusFailed, got)
	}
}
