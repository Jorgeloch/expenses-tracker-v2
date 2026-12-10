// Package domainerr defines the error categories shared by every layer.
//
// Domain and application code wrap these sentinels (fmt.Errorf("%w: ...", ErrValidation))
// so the HTTP layer can map an error to a status code with errors.Is, without knowing
// which entity or use case produced it.
package domainerr

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrValidation means the input breaks a domain rule (HTTP 422).
	ErrValidation = errors.New("validation error")
	// ErrNotFound means the resource doesn't exist or isn't visible to the current user (HTTP 404).
	ErrNotFound = errors.New("not found")
	// ErrConflict means the change clashes with existing data, e.g. a duplicate email (HTTP 409).
	ErrConflict = errors.New("conflict")
	// ErrUnauthorized means the caller isn't authenticated or the credentials are wrong (HTTP 401).
	ErrUnauthorized = errors.New("unauthorized")
	// ErrUnavailable means the service can't take the request right now, e.g. a full
	// processing queue; the client may retry later (HTTP 503).
	ErrUnavailable = errors.New("unavailable")
)

// Validation builds an ErrValidation with a formatted message.
func Validation(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
}

// ErrTooManyRequests means the caller exceeded a rate limit and may retry later (HTTP 429).
// Build it with TooManyRequests, which also says how long to wait.
var ErrTooManyRequests = errors.New("too many requests")

// TooManyRequestsError is an ErrTooManyRequests that carries the wait.
type TooManyRequestsError struct {
	// RetryAfter is how long until the limit lets the caller try again.
	RetryAfter time.Duration
}

// TooManyRequests builds the error of an exceeded rate limit.
func TooManyRequests(retryAfter time.Duration) error {
	return &TooManyRequestsError{RetryAfter: retryAfter}
}

// Error implements error.
func (e *TooManyRequestsError) Error() string {
	return fmt.Sprintf("%s: try again in %s", ErrTooManyRequests, e.RetryAfter.Round(time.Second))
}

// Is makes errors.Is(err, ErrTooManyRequests) true.
func (e *TooManyRequestsError) Is(target error) bool { return target == ErrTooManyRequests }
