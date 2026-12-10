package dto

// StopRecurringExpenseRequestDTO is the input of the StopRecurringExpense use case.
type StopRecurringExpenseRequestDTO struct {
	// ID comes from the path.
	ID string `json:"-"`
	// End is the last day of the series (inclusive).
	End string `json:"end" format:"date" example:"2027-06-30" validate:"required"`
} //@name StopRecurringExpenseRequest
