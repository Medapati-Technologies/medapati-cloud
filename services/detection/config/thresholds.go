package config

type Thresholds struct {
	CPUusage     float64
	MemoryUsage  float64
	ErrorRate    float64
	ResponseTime float64
}

func DefaultThresholds() Thresholds {
	return Thresholds{
		CPUusage:     80,
		MemoryUsage:  80,
		ErrorRate:    5,
		ResponseTime: 200,
	}
}
