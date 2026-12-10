package shared

import (
	"net/http"
	"time"
)

// Values of Response.Status.
const (
	StatusSuccess = "success"
	StatusError   = "error"
)

// Response is the envelope of every JSON response:
//
//	{"status": "success", "message": "OK", "data": {…}, "timestamp": "2026-12-08T14:03:00Z"}
//
// Errors use the same shape (see ErrorResponse). Responses without a body (204) and the
// Server-Sent Events streams aren't wrapped.
//
// In the OpenAPI annotations, the data is composed in: {object} shared.Response{data=dto.UserDTO}.
type Response struct {
	Status string `json:"status" enums:"success" example:"success"`
	// Message is the status text ("OK", "Created", "Accepted").
	Message   string    `json:"message" example:"OK"`
	Data      any       `json:"data"`
	Timestamp time.Time `json:"timestamp" example:"2026-12-08T14:03:00Z"`
} //@name Response

// NewResponse wraps data in the envelope of a successful response with status.
func NewResponse(status int, data any) Response {
	return Response{Status: StatusSuccess, Message: http.StatusText(status), Data: data, Timestamp: now()}
}

// now is the envelope timestamp: UTC, to the second (RFC 3339).
func now() time.Time { return time.Now().UTC().Truncate(time.Second) }
