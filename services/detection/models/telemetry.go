package models

type Telemetry struct {
	CPUusage    float64
	MemoryUsage float64
	ErrorRate   float64
	Latency     float64
	Service     bool
}
