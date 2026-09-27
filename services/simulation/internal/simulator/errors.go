package simulator

import "errors"

var (
	ErrScenarioNotFound = errors.New("scenario not found")
	ErrInvalidParam     = errors.New("invalid or disallowed parameter")
	ErrInvalidSchedule  = errors.New("scheduledFor must be in the future")
)
