package validator

import "errors"

var ErrValidationNotFound = errors.New("validation not found")

// ErrMissingTraceID is returned when a validation is attempted without an
// upstream TraceID. TraceID identifies the record, and only simulation-service
// may originate one, so this service cannot supply a substitute.
var ErrMissingTraceID = errors.New("traceId is required: only simulation-service may originate one")
