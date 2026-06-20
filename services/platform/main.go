package main

import (
    "log/slog"
    "os"
)

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    cfg := loadConfig()
    slog.Info("config loaded", "port", cfg.Port)

    db, err := connectDB(cfg.DBURL)
    if err != nil {
        slog.Error("failed to connect to postgres", "error", err)
        os.Exit(1)
    }
    defer db.Close()

    nc, err := connectNATS(cfg.NATSURL)
    if err != nil {
        slog.Error("failed to connect to nats", "error", err)
        os.Exit(1)
    }
    defer nc.Close()

    startServer(cfg.Port)
}