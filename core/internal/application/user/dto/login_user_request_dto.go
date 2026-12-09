package dto

// LoginUserRequestDTO is the input of the LoginUser use case.
type LoginUserRequestDTO struct {
	Email    string `json:"email" example:"jorge@example.com" validate:"required"`
	Password string `json:"password" example:"s3cret-pass" validate:"required"`
} //@name LoginRequest
