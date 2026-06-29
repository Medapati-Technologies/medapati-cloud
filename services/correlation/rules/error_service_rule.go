package rules

import (
	"time"

	correlationmodels "github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func CheckErrorService(errorRate float64, service bool) *correlationmodels.Correlation {

	if errorRate > 5 && !service {

		return &correlationmodels.Correlation{
			ID:          "corr-002",
			Name:        "Error and Service Down",
			Description: "High Error Rate with Service Down",
			Events: []string{
				"ERROR_RATE",
				"SERVICE_DOWN",
			},
			CreatedAt: time.Now(),
		}
	}

	return nil
}