package dto

// ShareDTO is the part of an expense a person owes: a `percent` (up to 2 decimals) or a
// fixed `amount`, never both. Leaving the share out means the whole amount.
type ShareDTO struct {
	Percent *string `json:"percent,omitempty" example:"50"`
	Amount  *string `json:"amount,omitempty" example:"40.00"`
} //@name Share
