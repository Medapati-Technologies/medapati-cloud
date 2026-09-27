package repository

import "testing"

func TestJoinServices(t *testing.T) {
	services := []string{
		"Order Service",
		"Payment Service",
		"Notification Service",
	}

	got := joinServices(services)

	want := "Order Service,Payment Service,Notification Service"

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestSplitServices(t *testing.T) {
	value := "Order Service,Payment Service,Notification Service"

	got := splitServices(value)

	want := []string{
		"Order Service",
		"Payment Service",
		"Notification Service",
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d services, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("expected %q, got %q", want[i], got[i])
		}
	}
}

func TestSplitServicesEmpty(t *testing.T) {
	got := splitServices("")

	if len(got) != 0 {
		t.Errorf("expected empty result, got %v", got)
	}
}
