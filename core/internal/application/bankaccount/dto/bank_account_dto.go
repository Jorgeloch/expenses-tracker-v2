package dto

// BankAccountDTO is a user's credit account at a bank.
type BankAccountDTO struct {
	ID         string `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	BankCode   string `json:"bankCode" example:"nubank"`
	Nickname   string `json:"nickname" example:"Personal"`
	ClosingDay int    `json:"closingDay" example:"1"`
	DueDay     int    `json:"dueDay" example:"9"`
} //@name BankAccount
