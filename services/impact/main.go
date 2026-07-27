package main

import "log/slog"

func main() {
	cfg := loadConfig()

	slog.Info("Starting Impact Service",
		"port", cfg.Port,
		"environment", cfg.Env,
	)

	startServer(cfg.Port)
}
