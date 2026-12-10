package dto

// IncomeBreakdownDTO splits a month's income; the parts add up to it.
type IncomeBreakdownDTO struct {
	Standalone string `json:"standalone" example:"300.00"`
	Recurring  string `json:"recurring" example:"6200.00"`
} //@name IncomeBreakdown
