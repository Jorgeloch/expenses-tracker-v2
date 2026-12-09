package dto

// RegisterUserRequestDTO is the input of the RegisterUser use case.
//
// `validate:"required"` only documents the field as required in the OpenAPI doc; the use
// case validates it, so a missing field gets the same 422 as any other invalid value.
type RegisterUserRequestDTO struct {
	Name     string `json:"name" example:"Jorge" validate:"required"`
	Email    string `json:"email" example:"jorge@example.com" validate:"required"`
	Password string `json:"password" example:"s3cret-pass" minLength:"8" maxLength:"256" validate:"required"`
} //@name RegisterRequest
