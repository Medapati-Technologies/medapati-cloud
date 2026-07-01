package config

type Thresholds struct {
	CPUusage    float64
	MemoryUsage float64
	ErrorRate   float64
	Latency     float64
}

func DefaultThresholds() Thresholds {
	return Thresholds{
		CPUusage:    80,
		MemoryUsage: 80,
		ErrorRate:   5,
		Latency:     200, //for now assuming milliseconds
	}
}
