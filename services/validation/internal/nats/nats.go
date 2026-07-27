package nats

import (
	"log"

	natslib "github.com/nats-io/nats.go"

	"medapati-cloud/internal/config"
)

func Connect(cfg *config.Config) (*natslib.Conn, error) {

	nc, err := natslib.Connect(cfg.NATSURL)

	if err != nil {
		return nil, err
	}

	log.Println("Connected to NATS:", cfg.NATSURL)

	return nc, nil
}

func Publish(
	nc *natslib.Conn,
	subject string,
	message []byte,
) error {

	return nc.Publish(subject, message)
}

// Subscribe wires up a handler for the given subject. validation-service
// consumes RecoveryStarted/RecoveryCompleted events on the "events.recovery"
// subject (see internal/validator/manager.go).
func Subscribe(
	nc *natslib.Conn,
	subject string,
	handler natslib.MsgHandler,
) (*natslib.Subscription, error) {

	return nc.Subscribe(subject, handler)
}
