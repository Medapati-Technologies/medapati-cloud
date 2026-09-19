package rules

import (
	"fmt"
	"testing"
)

func TestCheckMemory(t *testing.T) {
	tests := []struct {
		name      string
		memory    float64
		threshold float64
		wantEvent bool
	}{
		{"below threshold", 60, 80, false},
		{"at threshold (not exceeded)", 80, 80, false},
		{"just above threshold", 80.5, 80, true},
		{"well above threshold", 95, 80, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := CheckMemory(tt.memory, tt.threshold)

			if tt.wantEvent && event == nil {
				t.Fatalf("CheckMemory(%v, %v) = nil, want an event", tt.memory, tt.threshold)
			}
			if !tt.wantEvent && event != nil {
				t.Fatalf("CheckMemory(%v, %v) = %+v, want nil", tt.memory, tt.threshold, event)
			}
			if tt.wantEvent {
				wantPayload := fmt.Sprintf("Memory usage: %v", tt.memory)
				if event.Payload != wantPayload {
					t.Errorf("Payload = %v, want %v", event.Payload, wantPayload)
				}
			}
		})
	}
}
