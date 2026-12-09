package shared

// ErrorResponse is the JSON shape of every error response:
//
//	{"error": {"code": "validation_error", "message": "name must be provided"}}
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
} //@name Error

// ErrorDetail is the content of an ErrorResponse.
type ErrorDetail struct {
	// One of: bad_request, validation_error, unauthorized, not_found, conflict, internal_error.
	Code    string `json:"code" example:"validation_error"`
	Message string `json:"message" example:"validation error: name must be provided"`
} //@name ErrorDetail
