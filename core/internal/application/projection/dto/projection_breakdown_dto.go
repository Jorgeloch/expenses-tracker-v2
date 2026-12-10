package dto

// ProjectionBreakdownDTO splits a month's income and expenses.
type ProjectionBreakdownDTO struct {
	Income   IncomeBreakdownDTO  `json:"income"`
	Expenses ExpenseBreakdownDTO `json:"expenses"`
} //@name ProjectionBreakdown
