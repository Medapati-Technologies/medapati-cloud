package service

func CalculateSeverity(business int, services int, users int) (string, float64) {
	score := float64(business)*0.5 + float64(services)*0.3 + float64(users)*0.2

	switch {
	case score >= 80:
		return "Critical", score
	case score >= 60:
		return "High", score
	case score >= 40:
		return "Medium", score
	default:
		return "Low", score
	}
}
