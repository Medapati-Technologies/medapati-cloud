package consumer

import (
	"encoding/json"
	"testing"
)

func TestDecodeImpactEvent_AcceptsCanonicalAndReviewShapes(t *testing.T) {
	canonical := []byte(`{"eventId":"evt-1","eventType":"ImpactCalculated","traceId":"trace-1","correlationId":"corr-1","payload":{"incidentId":"INC-1","severity":"high","blastRadius":2,"affectedServices":["notification_service"],"impactSummary":"affected"}}`)
	review := []byte(`{"event_id":"evt-2","event_type":"ImpactAssessed","trace_id":"trace-2","correlation_id":"corr-2","incidentId":"INC-2","severity":"high","blastRadius":2,"affectedServices":["configuration_service"],"impactSummary":"affected"}`)

	for _, data := range [][]byte{canonical, review} {
		event, payload, err := decodeImpactEvent(data)
		if err != nil {
			t.Fatal(err)
		}
		if first(event.EventID, event.LegacyEventID) == "" || payload.IncidentID == "" || len(payload.AffectedServices) != 1 {
			t.Fatalf("unexpected decoded event: event=%+v payload=%+v", event, payload)
		}
		snapshot, err := json.Marshal(payload)
		if err != nil || len(snapshot) == 0 {
			t.Fatalf("impact snapshot was not serializable: %v", err)
		}
	}
}
