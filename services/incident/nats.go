package main

import (
	"log"

	"github.com/nats-io/nats.go"
)

// NATSClient wraps the NATS connection.
type NATSClient struct {
	conn *nats.Conn
}

// ConnectNATS establishes a connection to the NATS server.
func ConnectNATS(cfg Config) (*NATSClient, error) {

	conn, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to NATS Server")

	return &NATSClient{
		conn: conn,
	}, nil
}

// Publish sends an event to a NATS subject.
func (c *NATSClient) Publish(subject string, data []byte) error {
	return c.conn.Publish(subject, data)
}

// Subscribe listens for events on a NATS subject.
func (c *NATSClient) Subscribe(subject string, handler nats.MsgHandler) error {

	_, err := c.conn.Subscribe(subject, handler)
	if err != nil {
		return err
	}

	log.Println("Subscribed to:", subject)

	return nil
}

// Close terminates the NATS connection.
func (c *NATSClient) Close() {
	if c.conn != nil {
		c.conn.Close()
		log.Println("NATS connection closed")
	}
}
