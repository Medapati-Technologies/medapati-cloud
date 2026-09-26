// Package controller is the Workflow Service's HTTP boundary layer.
// Controllers parse requests into DTOs, call the Service layer, and
// map results back to response DTOs -- they contain no business
// logic themselves.
//
// ASSUMPTION: the sprint documents don't specify an HTTP router
// library. This service uses go-chi/chi/v5 -- a thin, idiomatic
// net/http-compatible router (URL params, middleware chaining) with
// no framework "magic" on top of the standard library, matching the
// platform's "Simple Over Clever" principle. Any other Medapati Cloud
// Go service should be able to read this code without prior chi
// experience.
package controller

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/response"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

// writeJSON serializes body as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// Headers are already sent at this point -- nothing more we
		// can do about the client response, but this must not be
		// swallowed silently.
		log.Printf("controller: failed to encode JSON response: %v", err)
	}
}

// writeError writes the shared error envelope.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, response.NewErrorResponse(code, message))
}

// decodeJSON reads and unmarshals a JSON request body. An empty body
// is treated as a decode error, since Create/Update always require one.
func decodeJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

// decodeOptionalJSON reads and unmarshals a JSON request body if one
// is present, and silently leaves dst at its zero value if the body
// is empty -- used by Cancel, whose request body is optional.
func decodeOptionalJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, dst)
}

// parseIDParam extracts the {id} path parameter shared by every
// single-workflow route.
//
// WorkflowID is a shared, cross-service ID string in the "wf-" format
// (Shared Keywords, Variables & Contracts Reference, section 9), not
// a bare UUID, so it's taken as-is rather than UUID-parsed. The only
// check performed here is "non-empty" -- unknown/malformed IDs still
// correctly surface as 404 (WORKFLOW_NOT_FOUND) from the repository
// lookup rather than 400, since well-formed-but-nonexistent and
// malformed IDs both mean "no such workflow".
func parseIDParam(r *http.Request) (string, error) {
	raw := chi.URLParam(r, "id")
	if raw == "" {
		return "", errors.New("id is required")
	}
	return raw, nil
}

// writeServiceError maps a Service-layer sentinel error to the
// correct HTTP status and error code from the Phase 4 API design.
// Any error that doesn't match a known sentinel is treated as an
// unexpected internal error -- callers never see raw internal detail
// (e.g. a SQL error string) in the response body.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, "WORKFLOW_NOT_FOUND", "Workflow does not exist")
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, service.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "INVALID_STATE_TRANSITION", err.Error())
	case errors.Is(err, service.ErrNotEditable):
		writeError(w, http.StatusConflict, "WORKFLOW_NOT_EDITABLE", err.Error())
	case errors.Is(err, service.ErrInProgress):
		writeError(w, http.StatusConflict, "WORKFLOW_IN_PROGRESS", err.Error())
	default:
		log.Printf("controller: unexpected service error: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
	}
}
