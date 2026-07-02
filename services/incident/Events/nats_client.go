package events

import (
	"log"

	"github.com/nats-io/nats.go"
)

type NATSClient struct {
	conn *nats.Conn
}

// Connect to NATS
func NewNATSClient(url string) (*NATSClient, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to NATS:", url)

	return &NATSClient{
		conn: conn,
	}, nil
}

// Publish an event
func (c *NATSClient) Publish(subject string, data []byte) error {
	return c.conn.Publish(subject, data)
}

// Subscribe to an event
func (c *NATSClient) Subscribe(subject string, handler nats.MsgHandler) error {
	_, err := c.conn.Subscribe(subject, handler)
	if err != nil {
		return err
	}

	log.Println("Subscribed to:", subject)
	return nil
}

// Close the connection
func (c *NATSClient) Close() {
	if c.conn != nil {
		c.conn.Close()
		log.Println("NATS connection closed")
	}
}
