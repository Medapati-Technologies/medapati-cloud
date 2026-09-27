// Package middleware holds cross-cutting HTTP concerns applied to
// every request: correlation ID propagation, structured logging, and
// panic recovery.
package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// contextKey is an unexported type so this package's context keys can
// never collide with keys set by other packages (a well-known Go
// pitfall of using a plain string as a context key).
type contextKey string

const correlationIDKey contextKey = "correlationId"

// correlationHeader is the HTTP header used to propagate a
// correlation ID between services, when a request is itself part of
// a larger chain (e.g. a frontend forwarding an operator action).
//
// NOTE: this HTTP-level correlation ID is a distinct concept from the
// workflow.correlationId domain field persisted on each workflow row.
// The domain field is inherited from the NATS event chain
// (ImpactCalculated -> WorkflowStarted -> ...) for Replay's timeline
// reconstruction. This middleware's correlation ID is purely for
// request tracing and log correlation across a single HTTP call and
// is not written to the database.
const correlationHeader = "X-Correlation-Id"

// Correlation ensures every request has a correlation ID: it reuses
// an inbound X-Correlation-Id header if present, otherwise generates
// one, stores it in the request context for downstream handlers and
// the Logging middleware, and echoes it back on the response so a
// caller can tie their request to server-side logs.
func Correlation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(correlationHeader)
		if id == "" {
			id = uuid.New().String()
		}

		w.Header().Set(correlationHeader, id)
		ctx := context.WithValue(r.Context(), correlationIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetCorrelationID retrieves the correlation ID stored by Correlation.
// Returns "" if called on a context that never passed through the
// middleware (e.g. in a unit test that doesn't need it).
func GetCorrelationID(ctx context.Context) string {
	id, _ := ctx.Value(correlationIDKey).(string)
	return id
}
