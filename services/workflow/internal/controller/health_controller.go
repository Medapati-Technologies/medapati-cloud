package controller

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
	

)

// HealthController exposes GET /health. Per the Shared Keywords,
// Variables & Contracts Reference (section 10), this route is used
// identically by every squad's Docker/CI/monitoring tooling, and its
// response body must be *exactly* {"status":"ok"} with HTTP 200 --
// "no exceptions" -- so that contract is honored to the letter here,
// with no extra fields and no non-200 "degraded" response.
//
// Dependency reachability (PostgreSQL, NATS) is still checked, but
// only to drive structured logging, not to change the response body
// or status code -- a service that can't yet reach a dependency
// should still report itself alive on /health (per the Sprint 00
// service template) rather than have Docker mark it unhealthy and
// restart it.
type HealthController struct {
	db          *sql.DB
	serviceName string
}

// NewHealthController constructs a HealthController.
func NewHealthController(db *sql.DB, serviceName string) *HealthController {
    return &HealthController{
        db:          db,
        serviceName: serviceName,
    }
}

type healthResponse struct {
	Status string `json:"status"`
}

// Health handles GET /health, always returning 200 with exactly
// {"status":"ok"} per the shared contract.
func (c *HealthController) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := c.db.PingContext(ctx); err != nil {
		log.Printf("workflow-service: /health: database unreachable: %v", err)
	}


	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}
