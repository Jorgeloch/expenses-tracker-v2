package dto

// ReceivableDTO is what a person tag owes the user. `due` is their part of what was already
// charged, `upcoming` their part of what is still to be charged (every remaining installment,
// but recurring expenses only up to 11 months ahead), `repaid` the incomes tagged with them
// already received, and `balance` = due - repaid (negative when they paid ahead).
type ReceivableDTO struct {
	TagID    string `json:"tagId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c20"`
	Name     string `json:"name" example:"Luiza"`
	Color    string `json:"color,omitempty" example:"#1a2b3c"`
	Due      string `json:"due" example:"236.84"`
	Upcoming string `json:"upcoming" example:"473.68"`
	Repaid   string `json:"repaid" example:"0.00"`
	Balance  string `json:"balance" example:"236.84"`
} //@name Receivable
