package models

import "time"

type Telemetry struct {
	CPUUsage    float64
	MemoryUsage float64
	ErrorRate   float64
	Service     bool
}

type Correlation struct {
	ID          string
	Name        string
	Description string
	Events      []string
	CreatedAt   time.Time
}