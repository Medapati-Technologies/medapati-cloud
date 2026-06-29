package engine

import (
	correlationmodels "github.com/medapati-cloud/medapati-cloud/services/correlation/models"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/rules"
)

func Evaluate(t correlationmodels.Telemetry) []correlationmodels.Correlation {

	var result []correlationmodels.Correlation

	if corr := rules.CheckCPUMemory(t.CPUUsage, t.MemoryUsage); corr != nil {
		result = append(result, *corr)
	}

	if corr := rules.CheckErrorService(t.ErrorRate, t.Service); corr != nil {
		result = append(result, *corr)
	}

	if corr := rules.CheckCPUError(t.CPUUsage, t.ErrorRate); corr != nil {
		result = append(result, *corr)
	}

	return result
}