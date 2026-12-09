package dto

// RegisterUserResponseDTO is the output of the RegisterUser use case: the new user and an
// access token, so the client is logged in right away.
type RegisterUserResponseDTO struct {
	Token string  `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  UserDTO `json:"user"`
} //@name RegisterResponse
