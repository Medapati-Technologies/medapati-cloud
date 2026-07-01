package events

type CorrelationEvent struct {
	CorrelationID string `json:"correlation_id"`
	Category      string `json:"category"`
}