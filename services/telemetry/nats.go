package main

import (
    "log/slog"

    "github.com/nats-io/nats.go"
)

func connectNATS(natsURL, serviceName string) (*nats.Conn, error) {
    nc, err := nats.Connect(natsURL, nats.Name(serviceName))
    if err != nil {
        return nil, err
    }

    slog.Info("connected to NATS", "url", natsURL)
    return nc, nil
}
