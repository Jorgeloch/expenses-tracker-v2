package dto

// BillTotalDTO is a bank account's bill due in a month: installments and card-charged
// recurring expenses, net of refunds.
type BillTotalDTO struct {
	BankAccountID string  `json:"bankAccountId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	BankCode      string  `json:"bankCode" example:"nubank"`
	Nickname      *string `json:"nickname,omitempty" example:"PJ"`
	Total         string  `json:"total" example:"2401.90"`
} //@name BillTotal
