package models

type Health struct {
    Status  string `json:"status"`
    Service string `json:"service"`
    Version string `json:"version"`
    TraceID string `json:"traceId"`
}
