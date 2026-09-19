package rules

import (
	"fmt"
	"testing"
)

func TestCheckErrorRate(t *testing.T) {
	tests := []struct {
		name      string
		rate      float64
		threshold float64
		wantEvent bool
	}{
		{"below threshold", 2, 5, false},
		{"at threshold (not exceeded)", 5, 5, false},
		{"just above threshold", 5.1, 5, true},
		{"well above threshold", 20, 5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := CheckErrorRate(tt.rate, tt.threshold)

			if tt.wantEvent && event == nil {
				t.Fatalf("CheckErrorRate(%v, %v) = nil, want an event", tt.rate, tt.threshold)
			}
			if !tt.wantEvent && event != nil {
				t.Fatalf("CheckErrorRate(%v, %v) = %+v, want nil", tt.rate, tt.threshold, event)
			}
			if tt.wantEvent {
				wantPayload := fmt.Sprintf("Error rate: %v", tt.rate)
				if event.Payload != wantPayload {
					t.Errorf("Payload = %v, want %v", event.Payload, wantPayload)
				}
			}
		})
	}
}
