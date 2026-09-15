package validator

import "github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"

// VerifyRecoveryOutcome turns the check results into a single verdict.
func VerifyRecoveryOutcome(checks []models.CheckResult) models.ValidationStatus {

	for _, check := range checks {
		if !check.Passed {
			return models.StatusFailed
		}
	}

	return models.StatusPassed
}
