package dto

// UpdateTagRequestDTO is the input of the UpdateTag use case. Nil fields are kept; an
// empty color clears it. A person tag can't become a normal one while a share uses it.
type UpdateTagRequestDTO struct {
	// ID comes from the path.
	ID       string  `json:"-"`
	Name     *string `json:"name" example:"Luiza" maxLength:"50"`
	Color    *string `json:"color" example:"#1a2b3c"`
	IsPerson *bool   `json:"isPerson" example:"true"`
} //@name UpdateTagRequest
