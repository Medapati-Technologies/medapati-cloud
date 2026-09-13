package models

import "time"

type EventFile struct {
	Events []TelemetryEvent `json:"Events"`
}

type TelemetryEvent struct {
	TraceID       string    `json:"TraceID"`
	EventID       string    `json:"EventID"`
	EventType     string    `json:"EventType"`
	Source        string    `json:"Source"`
	CorrelationID string    `json:"CorrelationID"`
	Timestamp     time.Time `json:"Timestamp"`
	Payload       Payload   `json:"Payload"`
}

type Payload struct {
	FailureType   string  `json:"FailureType"`
	Service       string  `json:"Service"`
	CPUUsage      float64 `json:"CPUUsage"`
	MemoryUsage   float64 `json:"MemoryUsage"`
	ResponseTime  float64 `json:"ResponseTime"`
	ErrorCount    int     `json:"ErrorCount"`
	ServiceStatus string  `json:"ServiceStatus"`
}

type Log struct {
	TraceID     string
	ID          int
	ServiceName string
	LogLevel    string
	Message     string
	FailureType string
	EventTime   time.Time
}

type Telemetry struct {
	TraceID       string
	ServiceName   string
	CPUUsage      float64
	MemoryUsage   float64
	DiskUsage     float64
	NetworkUsage  float64
	ErrorRate     float64
	ResponseTime  float64
	ServiceStatus bool
	Timestamp     time.Time
}
type CharlieTelemetry struct {
	CPUUsage     float64 `json:"cpuUsage"`
	MemoryUsage  float64 `json:"memoryUsage"`
	ErrorRate    float64 `json:"errorRate"`
	ResponseTime float64 `json:"responseTime"`
	Service      string  `json:"service"`
}
type SourceTelemetry struct {
	ID            int
	Service       string
	CPUUsage      float64
	MemoryUsage   float64
	ResponseTime  float64
	ErrorCount    int
	ServiceStatus string
	FailureType   string
}
