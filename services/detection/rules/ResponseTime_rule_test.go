package rules

import (
	"fmt"
	"testing"
)

func TestCheckResponseTime(t *testing.T) {
	tests := []struct {
		name      string
		latency   float64
		threshold float64
		wantEvent bool
	}{
		{"below threshold", 120, 200, false},
		{"at threshold (not exceeded)", 200, 200, false},
		{"just above threshold", 200.1, 200, true},
		{"well above threshold", 500, 200, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := CheckResponseTime(tt.latency, tt.threshold)

			if tt.wantEvent && event == nil {
				t.Fatalf("CheckLatency(%v, %v) = nil, want an event", tt.latency, tt.threshold)
			}
			if !tt.wantEvent && event != nil {
				t.Fatalf("CheckLatency(%v, %v) = %+v, want nil", tt.latency, tt.threshold, event)
			}
			if tt.wantEvent {
				wantPayload := fmt.Sprintf("Latency: %v", tt.latency)
				if event.Payload != wantPayload {
					t.Errorf("Payload = %v, want %v", event.Payload, wantPayload)
				}
			}
		})
	}
}
