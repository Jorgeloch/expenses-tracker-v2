package dto

// StopIncomeRequestDTO is the input of the StopIncome use case.
type StopIncomeRequestDTO struct {
	// ID comes from the path.
	ID string `json:"-"`
	// End is the last day of the series (inclusive).
	End string `json:"end" format:"date" example:"2027-06-30" validate:"required"`
} //@name StopIncomeRequest
