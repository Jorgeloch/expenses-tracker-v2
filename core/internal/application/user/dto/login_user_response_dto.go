package dto

// LoginUserResponseDTO is the output of the LoginUser use case.
type LoginUserResponseDTO struct {
	Token string  `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  UserDTO `json:"user"`
} //@name LoginResponse
