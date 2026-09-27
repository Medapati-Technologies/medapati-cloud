package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/db"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/middleware"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/profiles"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/scenario"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/simulator"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

func main() {

	cfg := LoadConfig()

	store := buildStore(cfg)

	nc, err := sharednats.Connect(cfg.NATSURL)
	var publisher simulator.Publisher
	if err != nil {
		log.Println("⚠️ NATS connection failed:", err)
		// publisher stays a true nil interface (not a typed-nil *nats.Conn),
		// so Manager's `if m.nc == nil` checks behave correctly instead of
		// panicking when it tries to call Publish on a nil connection.
	} else {
		log.Println("✅ Connected to NATS")
		defer nc.Close()
		publisher = nc
	}

	manager := simulator.NewManager(store, publisher)
	profileMgr := profiles.NewManager(store)
	scenarioGen := scenario.NewGenerator(store, store)
	handler := handlers.NewHandler(manager, profileMgr, scenarioGen)

    gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.TraceID())
	router.Use(middleware.Logger())

	// Platform health contract — GET /health -> 200 {"status":"ok"}
	router.GET("/health", handler.Health)

	// Failure Catalog Management
	router.GET("/taxonomy", handler.GetTaxonomy)
	router.GET("/catalog", handler.GetCatalog)
	router.GET("/catalog/:id", handler.GetCatalogEntry)

	// Failure Execution Engine (ad-hoc, catalog-driven)
	router.POST("/simulate/start/:scenarioId", handler.StartSimulation)
	router.POST("/failures/:id/trigger", handler.TriggerFailure)
	router.GET("/simulate", handler.ListSimulations)
	router.GET("/simulation/:id", handler.GetSimulation)
	router.POST("/simulation/:id/cancel", handler.CancelSimulation)

	// Simulation Profile Management
	router.POST("/profiles", handler.CreateProfile)
	router.GET("/profiles", handler.ListProfiles)
	router.GET("/profiles/:id", handler.GetProfile)
	router.PUT("/profiles/:id", handler.UpdateProfile)
	router.DELETE("/profiles/:id", handler.DeleteProfile)

	// Failure Scenario Generation (Profile + Catalog -> ScenarioPlan) and
	// execution of the generated plan through the Failure Execution Engine.
	router.POST("/scenarios/generate/:profileId", handler.GenerateScenario)
	router.GET("/scenarios", handler.ListScenarioPlans)
	router.GET("/scenarios/:id", handler.GetScenarioPlan)
	router.POST("/scenarios/:id/execute", handler.ExecuteScenarioPlan)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("🚀 Simulation Service running on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Forced shutdown: %v", err)
	}

	log.Println("✅ Server exited cleanly")
}

// buildStore selects the persistence backend. Production runs against
// Postgres (service-owned data must survive restarts); STORAGE_BACKEND=memory
// is available for local development or environments without a database.
func buildStore(cfg *Config) storage.Store {
	if cfg.StorageBackend == "memory" {
		log.Println("⚠️ STORAGE_BACKEND=memory — simulations/profiles/plans will NOT persist across restarts")
		return storage.NewMemoryStore()
	}

	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to PostgreSQL: %v", err)
	}

	pgStore, err := storage.NewPostgresStore(database)
	if err != nil {
		log.Fatalf("❌ Failed to initialize Postgres schema: %v", err)
	}

	log.Println("✅ Using Postgres-backed storage")
	return pgStore
}
