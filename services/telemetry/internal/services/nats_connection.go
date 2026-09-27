package services

import (
	"github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

func ConnectToNATS(natsURL string) (*nats.Client, error) {
	return nats.Connect(natsURL)
}
