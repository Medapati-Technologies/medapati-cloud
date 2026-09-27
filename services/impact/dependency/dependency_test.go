package dependency

import "testing"

func TestDependencyMap(t *testing.T) {
	tests := []struct {
		service string
		want    []string
	}{
		{
			service: "User Service",
			want: []string{
				"Order Service",
				"Payment Service",
				"Notification Service",
			},
		},
		{
			service: "Order Service",
			want: []string{
				"Inventory Service",
				"Payment Service",
			},
		},
		{
			service: "Payment Service",
			want: []string{
				"Bank Service",
				"Notification Service",
			},
		},
		{
			service: "Inventory Service",
			want: []string{
				"Warehouse Service",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.service, func(t *testing.T) {
			got := dependencyMap[tt.service]

			if len(got) != len(tt.want) {
				t.Fatalf(
					"expected %d dependencies, got %d",
					len(tt.want),
					len(got),
				)
			}

			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf(
						"expected dependency %q, got %q",
						tt.want[i],
						got[i],
					)
				}
			}
		})
	}
}

func TestUnknownService(t *testing.T) {
	service := "Unknown Service"

	if _, exists := dependencyMap[service]; exists {
		t.Errorf("expected unknown service to have no dependency mapping")
	}
}
