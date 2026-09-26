package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/medapati-cloud/medapati-cloud/pkg/database"
	"github.com/medapati-cloud/medapati-cloud/pkg/nats"

	"impact/config"
	"impact/events"
	"impact/internal/handlers"
	internalRepo "impact/internal/repository"
	"impact/internal/routes"
	"impact/internal/service"
	impactRepo "impact/repository"
)

const dbSchema = "impact_service"

func main() {
	cfg := config.LoadConfig()
	if cfg.Port == "" || cfg.DBURL == "" || cfg.NATSURL == "" {
		slog.Error("missing required environment variables", "PORT", cfg.Port == "", "DB_URL", cfg.DBURL == "", "NATS_URL", cfg.NATSURL == "")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := ensureSchema(ctx, cfg.DBURL, dbSchema); err != nil {
		slog.Error("failed to ensure database schema", "error", err)
		os.Exit(1)
	}

	db, err := database.Connect(database.Config{
		DSN:          cfg.DBURL,
		SchemaName:   dbSchema,
		MaxOpenConns: 10,
		MaxIdleConns: 5,
	})
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := applySchema(ctx, db, "schema.sql"); err != nil {
		slog.Error("failed to apply database migrations", "error", err)
		os.Exit(1)
	}

	internalRepository := internalRepo.NewRepository(db)
	impactRepository := impactRepo.NewImpactRepository(db)
	impactService := service.NewImpactService(internalRepository)
	impactHandler := handlers.NewImpactHandler(impactService)

	routes.RegisterRoutes(impactHandler)

	natsClient, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		slog.Error("failed to connect to NATS", "error", err)
		os.Exit(1)
	}
	defer natsClient.Close()

	if err := events.StartIncidentSubscriber(natsClient, impactRepository); err != nil {
		slog.Error("failed to subscribe to incident.created", "error", err)
		os.Exit(1)
	}

	slog.Info("Impact Service started", "port", cfg.Port)

	if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func ensureSchema(ctx context.Context, dbURL, schema string) error {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %q", schema))
	return err
}

func applySchema(ctx context.Context, db *sql.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	contents, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, string(contents))
	return err
}
