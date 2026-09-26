package severity

import "testing"

func TestCalculateSeverity(t *testing.T) {
	tests := []struct {
		name  string
		count int
		want  string
	}{
		{
			name:  "Low severity",
			count: 0,
			want:  "low",
		},
		{
			name:  "Medium severity",
			count: 1,
			want:  "medium",
		},
		{
			name:  "Medium severity upper limit",
			count: 2,
			want:  "medium",
		},
		{
			name:  "High severity",
			count: 3,
			want:  "high",
		},
		{
			name:  "High severity upper limit",
			count: 4,
			want:  "high",
		},
		{
			name:  "Critical severity",
			count: 5,
			want:  "critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateSeverity(tt.count)

			if got != tt.want {
				t.Errorf(
					"CalculateSeverity(%d) = %s, want %s",
					tt.count,
					got,
					tt.want,
				)
			}
		})
	}
}
