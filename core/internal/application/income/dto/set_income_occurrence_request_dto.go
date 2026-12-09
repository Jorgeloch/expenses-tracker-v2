package dto

// SetIncomeOccurrenceRequestDTO is the input of the SetIncomeOccurrence use case: either a
// new amount for that occurrence or `skipped: true`.
type SetIncomeOccurrenceRequestDTO struct {
	// ID and Date come from the path.
	ID      string  `json:"-"`
	Date    string  `json:"-"`
	Amount  *string `json:"amount" example:"6200.00"`
	Skipped bool    `json:"skipped" example:"false"`
} //@name SetIncomeOccurrenceRequest
