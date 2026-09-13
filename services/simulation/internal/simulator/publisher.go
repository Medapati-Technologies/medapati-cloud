package simulator

import "github.com/Medapati-Technologies/medapati-cloud/pkg/events"

// Publisher is the minimal event publisher required by the simulation manager.
// The concrete implementation is the shared pkg/nats Client.
type Publisher interface {
	Publish(subject string, event events.Event) error
}
