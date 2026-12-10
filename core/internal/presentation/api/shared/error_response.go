package shared

import "time"

// ErrorResponse is the JSON shape of every error response, the Response envelope with the
// error code as data:
//
//	{"status": "error", "message": "validation error: name must be provided",
//	 "data": {"code": "validation_error"}, "timestamp": "2026-12-08T14:03:00Z"}
type ErrorResponse struct {
	Status    string    `json:"status" enums:"error" example:"error"`
	Message   string    `json:"message" example:"validation error: name must be provided"`
	Data      ErrorData `json:"data"`
	Timestamp time.Time `json:"timestamp" example:"2026-12-08T14:03:00Z"`
} //@name Error

// ErrorData is the data of an ErrorResponse.
type ErrorData struct {
	// One of: bad_request, validation_error, unauthorized, not_found, method_not_allowed,
	// conflict, payload_too_large, unsupported_media_type, too_many_requests, unavailable,
	// internal_error.
	Code string `json:"code" example:"validation_error"`
} //@name ErrorData

// NewErrorResponse builds the envelope of an error.
func NewErrorResponse(code, message string) ErrorResponse {
	return ErrorResponse{Status: StatusError, Message: message, Data: ErrorData{Code: code}, Timestamp: now()}
}
