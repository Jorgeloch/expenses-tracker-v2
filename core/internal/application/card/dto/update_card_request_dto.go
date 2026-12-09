package dto

// UpdateCardRequestDTO is the input of the UpdateCard use case. Nil fields are kept.
type UpdateCardRequestDTO struct {
	// ID comes from the path.
	ID         string  `json:"-"`
	LastDigits *string `json:"lastDigits" example:"2265" minLength:"4" maxLength:"4"`
	Nickname   *string `json:"nickname" example:"Physical" maxLength:"60"`
} //@name UpdateCardRequest
