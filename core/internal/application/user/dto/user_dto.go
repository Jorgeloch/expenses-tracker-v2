package dto

// UserDTO is the public view of a user, returned by every user use case. The password hash
// never leaves the domain.
type UserDTO struct {
	ID    string `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c00"`
	Name  string `json:"name" example:"Jorge"`
	Email string `json:"email" example:"jorge@example.com"`
} //@name User
