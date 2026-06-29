package rules

import (
	"time"

	correlationmodels "github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func CheckCPUMemory(cpu float64, memory float64) *correlationmodels.Correlation {

	if cpu > 80 && memory > 80 {

		return &correlationmodels.Correlation{
			ID:          "corr-001",
			Name:        "CPU and Memory",
			Description: "High CPU and High Memory detected",
			Events: []string{
				"CPU_USAGE",
				"MEMORY_USAGE",
			},
			CreatedAt: time.Now(),
		}
	}

	return nil
}