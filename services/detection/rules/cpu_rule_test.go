package rules

import (
	"fmt"
	"testing"
)

func TestCheckCPU(t *testing.T) {
	tests := []struct {
		name      string
		cpu       float64
		threshold float64
		wantEvent bool
	}{
		{"below threshold", 50, 80, false},
		{"at threshold (not exceeded)", 80, 80, false},
		{"just above threshold", 80.01, 80, true},
		{"well above threshold", 95, 80, true},
		{"zero usage", 0, 80, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := CheckCPU(tt.cpu, tt.threshold)

			if tt.wantEvent && event == nil {
				t.Fatalf("CheckCPU(%v, %v) = nil, want an event", tt.cpu, tt.threshold)
			}
			if !tt.wantEvent && event != nil {
				t.Fatalf("CheckCPU(%v, %v) = %+v, want nil", tt.cpu, tt.threshold, event)
			}
			if !tt.wantEvent {
				return
			}

			wantPayload := fmt.Sprintf("CPU usage: %v", tt.cpu)
			if event.Payload != wantPayload {
				t.Errorf("Payload = %v, want %v", event.Payload, wantPayload)
			}
			if event.Source != "DetectionService" {
				t.Errorf("Source = %q, want %q", event.Source, "DetectionService")
			}
			if event.EventID == "" {
				t.Error("EventID should not be empty")
			}
			if event.DetectionID == "" {
				t.Error("DetectionID should not be empty")
			}
			if event.Timestamp.IsZero() {
				t.Error("Timestamp should be set")
			}
		})
	}
}

func TestCheckCPU_UniqueEventIDs(t *testing.T) {
	e1 := CheckCPU(90, 80)
	e2 := CheckCPU(90, 80)

	if e1 == nil || e2 == nil {
		t.Fatal("expected both calls to produce events")
	}
	if e1.EventID == e2.EventID {
		t.Errorf("expected unique EventIDs across calls, got the same value twice: %q", e1.EventID)
	}
}
