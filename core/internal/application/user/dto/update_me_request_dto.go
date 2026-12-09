package dto

// UpdateMeRequestDTO is the input of the UpdateMe use case. Nil fields are kept unchanged.
type UpdateMeRequestDTO struct {
	Name *string `json:"name" example:"Jorge Loch"`
} //@name UpdateMeRequest
