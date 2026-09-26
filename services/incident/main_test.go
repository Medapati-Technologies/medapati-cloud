package main

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/incident/internal/models"
)

func TestValidStateTransition(t *testing.T) {
	tests := []struct {
		current string
		next    string
		valid   bool
	}{
		{models.StatusOpen, models.StatusInvestigating, true},
		{models.StatusInvestigating, models.StatusRecovering, true},
		{models.StatusInvestigating, models.StatusResolved, true},
		{models.StatusRecovering, models.StatusResolved, true},
		{models.StatusOpen, models.StatusResolved, false},
		{models.StatusResolved, models.StatusInvestigating, false},
		{models.StatusRecovering, "CLOSED", false},
	}
	for _, tt := range tests {
		if got := validStateTransition(tt.current, tt.next); got != tt.valid {
			t.Errorf("validStateTransition(%q, %q) = %v, want %v", tt.current, tt.next, got, tt.valid)
		}
	}
}
