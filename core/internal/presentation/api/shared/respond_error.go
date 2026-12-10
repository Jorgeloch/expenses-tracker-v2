package shared

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// RespondError maps a domain error category to an HTTP status (422, 404, 409, 401, 429, 503)
// and writes the error body.
//
// Unknown errors become a 500 with a generic message; the real error is only logged, so
// internal details (SQL, file paths) never reach the client.
func RespondError(c *gin.Context, err error) {
	status, code := http.StatusInternalServerError, "internal_error"
	message := "internal error"

	switch {
	case errors.Is(err, domainerr.ErrValidation):
		status, code, message = http.StatusUnprocessableEntity, "validation_error", err.Error()
	case errors.Is(err, domainerr.ErrNotFound):
		status, code, message = http.StatusNotFound, "not_found", err.Error()
	case errors.Is(err, domainerr.ErrConflict):
		status, code, message = http.StatusConflict, "conflict", err.Error()
	case errors.Is(err, domainerr.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "unauthorized", err.Error()
	case errors.Is(err, domainerr.ErrTooManyRequests):
		status, code, message = http.StatusTooManyRequests, "too_many_requests", err.Error()
		c.Header("Retry-After", strconv.Itoa(retryAfterSeconds(err)))
	case errors.Is(err, domainerr.ErrUnavailable):
		status, code, message = http.StatusServiceUnavailable, "unavailable", err.Error()
		c.Header("Retry-After", "60")
	default:
		slog.ErrorContext(c.Request.Context(), "request failed",
			"method", c.Request.Method, "path", c.FullPath(), "error", err)
	}

	WriteError(c, status, code, message)
}

// retryAfterSeconds is the wait of a rate-limit error in whole seconds, rounded up, at least 1.
func retryAfterSeconds(err error) int {
	var limited *domainerr.TooManyRequestsError
	if !errors.As(err, &limited) {
		return 1
	}
	seconds := int((limited.RetryAfter + time.Second - 1) / time.Second)
	return max(seconds, 1)
}

// WriteError aborts the request with the error envelope.
func WriteError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, NewErrorResponse(code, message))
}

// RespondBadRequest is used when the request body or query string can't be decoded at all.
func RespondBadRequest(c *gin.Context, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(c, http.StatusRequestEntityTooLarge, "payload_too_large", "request body is too large")
		return
	}
	WriteError(c, http.StatusBadRequest, "bad_request", "invalid request: "+err.Error())
}
