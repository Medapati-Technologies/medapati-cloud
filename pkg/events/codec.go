// Package events — codec.go
//
// Encode/Decode are thin wrappers around encoding/json, isolated here
// so the wire format can change later (e.g. to protobuf) without
// touching every service that imports pkg/events (Shared Package Spec §3.4).
package events

import "encoding/json"

// Encode marshals an Event into its wire format (currently JSON).
func Encode(e Event) ([]byte, error) {
	return json.Marshal(e)
}

// Decode unmarshals wire-format bytes back into an Event.
func Decode(data []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(data, &e); err != nil {
		return Event{}, err
	}
	return e, nil
}
