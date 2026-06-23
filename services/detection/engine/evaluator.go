package engine

import (
	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
	"github.com/medapati-cloud/medapati-cloud/services/detection/rules"
)

func Evaluate(t models.Telemetry) []events.Event {
	var result []events.Event

	if event := rules.CheckCPU(t.CPUusage); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckMemory(t.MemoryUsage); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckErrorRate(t.ErrorRate); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckService(t.Service); event != nil {
		result = append(result, *event)
	}

	return result
}
