package correlation

import (
	"fmt"
	"time"
)

var Correlations []Correlation

func CorrelateEvent(event Event) Correlation {

	for i := range Correlations {

		if Correlations[i].Service == event.Service {

			Correlations[i].Events = append(Correlations[i].Events, event)

			return Correlations[i]
		}
	}

	correlation := Correlation{
		CorrelationID: fmt.Sprintf("CORR-%d", len(Correlations)+1),
		Service:       event.Service,
		Severity:      event.Severity,
		Events:        []Event{event},
		Status:        "ACTIVE",
		CreatedAt:     time.Now(),
	}

	Correlations = append(Correlations, correlation)

	return correlation
}