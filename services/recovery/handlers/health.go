package handlers

import (
	"database/sql"
	"net/http"

	"github.com/nats-io/nats.go"
)

type HealthHandler struct {
	db *sql.DB
	nc *nats.Conn
}

func NewHealthHandler(
	db *sql.DB,
	nc *nats.Conn,
) *HealthHandler {
	return &HealthHandler{
		db: db,
		nc: nc,
	}
}

func (h *HealthHandler) Health(
	w http.ResponseWriter,
	r *http.Request,
) {
	databaseUp := false
	natsUp := false

	if h.db != nil {
		databaseUp = h.db.Ping() == nil
	}

	if h.nc != nil {
		natsUp = h.nc.IsConnected()
	}

	status := "ok"
	code := http.StatusOK

	if !databaseUp || !natsUp {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	// Flat response, as documented in docs/README.md.
	respondRaw(
		w,
		code,
		map[string]any{
			"service":  "recovery-service",
			"status":   status,
			"database": databaseUp,
			"nats":     natsUp,
		},
	)
}