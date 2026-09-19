package rules

import "testing"

func TestNewEventID_HasCorrectPrefix(t *testing.T) {
	id := NewEventID()
	if len(id) < 4 || id[:4] != "evt-" {
		t.Errorf("NewEventID() = %q, want it to start with %q", id, "evt-")
	}
}

func TestNewDetID_HasCorrectPrefix(t *testing.T) {
	id := NewDetID()
	if len(id) < 4 || id[:4] != "det-" {
		t.Errorf("NewDetID() = %q, want it to start with %q", id, "det-")
	}
}

func TestNewEventID_Unique(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := NewEventID()
		if seen[id] {
			t.Fatalf("duplicate EventID generated: %q", id)
		}
		seen[id] = true
	}
}
