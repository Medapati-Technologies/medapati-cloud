package validator

import "github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"

func ServiceHealthValidation(checks []models.CheckResult) bool {
	for _, check := range checks {
		if !check.Passed {
			return false
		}
	}
	return true
}
