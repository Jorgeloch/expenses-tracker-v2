package dto

// ProjectionPageDTO is the range a projection page covers, after the requested range was
// adjusted to the bounds.
type ProjectionPageDTO struct {
	From string `json:"from" example:"2026-12"`
	To   string `json:"to" example:"2026-12"`
	// Next is the `from` of the next page, or null when the requested range is done.
	Next *string `json:"next" example:"2027-01"`
} //@name ProjectionPage
