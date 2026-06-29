package correlation

import "time"

type Event struct {
	EventID   string    `json:"event_id"`
	Service   string    `json:"service"`
	Rule      string    `json:"rule"`
	Severity  string    `json:"severity"`
	Timestamp time.Time `json:"timestamp"`
}

type Correlation struct {
	CorrelationID string    `json:"correlation_id"`
	Service       string    `json:"service"`
	Severity      string    `json:"severity"`
	Events        []Event   `json:"events"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}
