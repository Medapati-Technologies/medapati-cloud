package main

import "testing"

func TestLoadConfigUsesComposeEnvironmentVariables(t *testing.T) {
	t.Setenv("PORT", "8081")
	t.Setenv("DB_URL", "postgres://medapati123DB:medapati_cloud@postgres:5432/medapati_cloud?sslmode=disable")
	t.Setenv("NATS_URL", "nats://nats:4222")

	cfg := loadConfig()

	if cfg.Port != "8081" {
		t.Fatalf("expected port 8081, got %q", cfg.Port)
	}

	if cfg.DatabaseURL != "postgres://medapati123DB:medapati_cloud@postgres:5432/medapati_cloud?sslmode=disable" {
		t.Fatalf("expected DB_URL to be used, got %q", cfg.DatabaseURL)
	}

	if cfg.NATSURL != "nats://nats:4222" {
		t.Fatalf("expected NATS_URL to be used, got %q", cfg.NATSURL)
	}
}
