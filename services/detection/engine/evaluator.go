package engine

import (
	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/detection/config"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
	"github.com/medapati-cloud/medapati-cloud/services/detection/rules"
)

func Evaluate(t models.Telemetry) []events.Event {
	var result []events.Event
	cfg := config.DefaultThresholds()
	if event := rules.CheckCPU(t.CPUusage, cfg.CPUusage); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckMemory(t.MemoryUsage, cfg.MemoryUsage); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckErrorRate(t.ErrorRate, cfg.ErrorRate); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckService(t.Service); event != nil {
		result = append(result, *event)
	}
	if event := rules.CheckLatency(t.Latency, cfg.Latency); event != nil {
		result = append(result, *event)
	}

	return result
}
