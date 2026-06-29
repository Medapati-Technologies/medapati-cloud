package rules

import (
	"time"

	correlationmodels "github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func CheckCPUError(cpu float64, errorRate float64) *correlationmodels.Correlation {

	if cpu > 80 && errorRate > 5 {

		return &correlationmodels.Correlation{
			ID:          "corr-003",
			Name:        "CPU and Error",
			Description: "High CPU with High Error Rate",
			Events: []string{
				"CPU_USAGE",
				"ERROR_RATE",
			},
			CreatedAt: time.Now(),
		}
	}

	return nil
}
