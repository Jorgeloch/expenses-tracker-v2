package dto

// GetProjectionRequestDTO is the input of the GetProjection use case, read from the query
// string. Empty fields use their defaults.
type GetProjectionRequestDTO struct {
	// From is the first month (YYYY-MM); the current month by default. A month before the
	// first record is raised to it.
	From string `form:"from"`
	// To is the last month (YYYY-MM); the current month by default. It is lowered to the
	// last month that can be projected.
	To string `form:"to"`
	// Limit is how many months a page has (default 12 when absent, at most 24; an explicit
	// 0 is invalid).
	Limit *int `form:"limit"`
}
