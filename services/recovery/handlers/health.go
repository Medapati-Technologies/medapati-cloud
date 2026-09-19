package handlers

import (
	"database/sql"
	"net/http"

	sharedhttp "github.com/medapati-cloud/medapati-cloud/pkg/http"
	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
)

type HealthHandler struct {
	db *sql.DB
	nc *sharednats.Client
}

func NewHealthHandler(
	db *sql.DB,
	nc *sharednats.Client,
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

	sharedhttp.JSON(
		w,
		code,
		status,
		map[string]any{
			"service":  "recovery-service",
			"status":   status,
			"database": databaseUp,
			"nats":     natsUp,
		},
	)
}