package dto

// ProjectionDTO is one page of the monthly projection.
type ProjectionDTO struct {
	Months []MonthProjectionDTO `json:"months"`
	Page   ProjectionPageDTO    `json:"page"`
	Bounds ProjectionBoundsDTO  `json:"bounds"`
} //@name Projection
