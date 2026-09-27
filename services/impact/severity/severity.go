package severity

const (
	Low      = "low"
	Medium   = "medium"
	High     = "high"
	Critical = "critical"
)

func CalculateSeverity(count int) string {

	switch {
	case count == 0:
		return Low
	case count <= 2:
		return Medium
	case count <= 4:
		return High
	default:
		return Critical
	}
}
