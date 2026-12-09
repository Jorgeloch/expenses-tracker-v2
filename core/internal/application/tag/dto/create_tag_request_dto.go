package dto

// CreateTagRequestDTO is the input of the CreateTag use case. Names are unique per user,
// ignoring case.
type CreateTagRequestDTO struct {
	Name     string `json:"name" example:"Luiza" maxLength:"50" validate:"required"`
	Color    string `json:"color" example:"#1a2b3c"`
	IsPerson bool   `json:"isPerson" example:"true"`
} //@name CreateTagRequest
