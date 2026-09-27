package main

import "testing"

func TestLoadConfigAcceptsDatabaseURLAlias(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example/db")
	t.Setenv("NATS_URL", "nats://nats:4222")
	t.Setenv("PORT", "9000")

	cfg := loadConfig()
	if cfg.DBURL != "postgres://example/db" {
		t.Fatalf("expected DATABASE_URL to populate DBURL, got %q", cfg.DBURL)
	}
	if cfg.NATSURL != "nats://nats:4222" {
		t.Fatalf("expected NATS_URL to populate NATSURL, got %q", cfg.NATSURL)
	}
	if cfg.Port != "9000" {
		t.Fatalf("expected PORT to populate Port, got %q", cfg.Port)
	}
}
