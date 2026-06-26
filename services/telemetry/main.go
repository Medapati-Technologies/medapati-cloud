package main

import (
    "context"
    "log/slog"
    "os"
    "os/signal"
    "syscall"

    "telemetry-collector/db"
)

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    cfg := loadConfig()
    slog.Info("config loaded", "port", cfg.Port, "db_url", cfg.DBURL, "nats_url", cfg.NATSURL, "service_name", cfg.ServiceName)

    if cfg.DBURL == "" {
        slog.Error("missing DB_URL")
        os.Exit(1)
    }
    if cfg.NATSURL == "" {
        slog.Error("missing NATS_URL")
        os.Exit(1)
    }

    conn, err := db.Connect(cfg.DBURL)
    if err != nil {
        slog.Error("failed to connect to postgres", "error", err)
        os.Exit(1)
    }
    defer conn.Close(context.Background())

    nc, err := connectNATS(cfg.NATSURL, cfg.ServiceName)
    if err != nil {
        slog.Error("failed to connect to nats", "error", err)
        os.Exit(1)
    }
    defer nc.Close()

    stopCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    if err := startServer(cfg.Port, stopCtx); err != nil {
        slog.Error("server failed", "error", err)
        os.Exit(1)
    }
}
