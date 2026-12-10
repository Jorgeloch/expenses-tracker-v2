package dto

// ProjectionBoundsDTO is how far the projection can go: from the month of the user's first
// record (the current month when there is none) to the last month that can be projected.
type ProjectionBoundsDTO struct {
	First string `json:"first" example:"2025-06"`
	Last  string `json:"last" example:"2027-11"`
} //@name ProjectionBounds
