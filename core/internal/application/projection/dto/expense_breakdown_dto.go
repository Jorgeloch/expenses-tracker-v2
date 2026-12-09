package dto

// ExpenseBreakdownDTO splits a month's expenses: cash, recurring and the bills add up to
// them.
type ExpenseBreakdownDTO struct {
	// Cash is the cash expenses net of cash refunds.
	Cash string `json:"cash" example:"420.00"`
	// Recurring is the recurring expenses not charged to a bank account.
	Recurring string `json:"recurring" example:"1500.00"`
	// Bills are the bills due this month, one per bank account.
	Bills []BillTotalDTO `json:"bills"`
	// Refunds is informational: it is already subtracted from cash and the bills.
	Refunds string `json:"refunds" example:"50.00"`
} //@name ExpenseBreakdown
