package dto

// SetRecurringExpenseOccurrenceRequestDTO is the input of the SetRecurringExpenseOccurrence
// use case: either a new amount for that occurrence or `skipped: true`.
type SetRecurringExpenseOccurrenceRequestDTO struct {
	// ID and Date come from the path.
	ID      string  `json:"-"`
	Date    string  `json:"-"`
	Amount  *string `json:"amount" example:"2100.00"`
	Skipped bool    `json:"skipped" example:"false"`
} //@name SetRecurringExpenseOccurrenceRequest
