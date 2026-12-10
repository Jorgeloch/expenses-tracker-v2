package dto

// RefreshSessionRequestDTO is the input of the RefreshSession use case.
type RefreshSessionRequestDTO struct {
	RefreshToken string `json:"refreshToken" example:"q1w2e3r4t5y6u7i8o9p0a1s2d3f4g5h6j7k8l9z0x1c" validate:"required"`
} //@name RefreshRequest
