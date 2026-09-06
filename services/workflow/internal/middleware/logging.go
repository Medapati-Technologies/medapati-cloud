package middleware

import (
	"log"
	"net/http"
	"time"
)

// statusRecorder wraps http.ResponseWriter to capture the status code
// a handler actually sent -- the standard library gives no way to
// read this back otherwise, since WriteHeader is write-only.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(status int) {
	rec.status = status
	rec.ResponseWriter.WriteHeader(status)
}

// Logging emits one structured line per request: method, path, status,
// duration, and correlation ID. Placed after Correlation in the chain
// so the correlation ID is already in context by the time this runs.
//
// ASSUMPTION: the platform-wide structured logging format isn't
// specified in the sprint docs, so this uses the standard library
// "log" package with a consistent key=value line shape. Swapping in a
// shared platform logging package (if Core publishes one) would only
// require changing this one file.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf(
			"method=%s path=%s status=%d duration_ms=%d correlation_id=%s",
			r.Method, r.URL.Path, rec.status, time.Since(start).Milliseconds(), GetCorrelationID(r.Context()),
		)
	})
}
