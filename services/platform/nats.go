package main

import (
    "log/slog"
    "github.com/nats-io/nats.go"
)

func connectNATS(natsURL string) (*nats.Conn, error) {
    nc, err := nats.Connect(natsURL)
    if err != nil {
        return nil, err
    }
    slog.Info("connected to NATS")
    return nc, nil
}