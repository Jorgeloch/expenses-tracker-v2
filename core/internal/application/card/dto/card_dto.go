package dto

// CardDTO is a credit card of a bank account.
type CardDTO struct {
	ID            string `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	BankAccountID string `json:"bankAccountId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	LastDigits    string `json:"lastDigits" example:"9420"`
	Nickname      string `json:"nickname" example:"Virtual"`
} //@name Card
