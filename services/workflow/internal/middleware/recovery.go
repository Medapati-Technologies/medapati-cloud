package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/response"
)

// Recovery catches any panic from a handler further down the chain,
// logs it with a stack trace, and returns a well-formed 500 instead
// of letting the connection die -- one bad request must not take the
// whole service down.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf(
					"panic recovered: %v\ncorrelation_id=%s\n%s",
					rec, GetCorrelationID(r.Context()), debug.Stack(),
				)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				body := response.NewErrorResponse("INTERNAL_ERROR", "An unexpected error occurred")
				if err := json.NewEncoder(w).Encode(body); err != nil {
					log.Printf("middleware: failed to encode panic error response: %v", err)
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}
