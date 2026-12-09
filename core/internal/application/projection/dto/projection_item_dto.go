package dto

// ProjectionItemDTO is one amount that moves a month's balance.
type ProjectionItemDTO struct {
	Kind string `json:"kind" enums:"INCOME,RECURRING_INCOME,CASH_EXPENSE,INSTALLMENT,RECURRING_EXPENSE" example:"INSTALLMENT"`
	// Date is the income or occurrence date, or the purchase date of an installment.
	Date        string `json:"date" format:"date" example:"2026-11-20"`
	Description string `json:"description" example:"Phone"`
	// Amount is signed as it affects the balance: incomes and refunds are positive,
	// expenses negative.
	Amount string `json:"amount" example:"-100.00"`
	// SourceID is the income, expense or recurring expense the item comes from.
	SourceID      string  `json:"sourceId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c03"`
	BankAccountID *string `json:"bankAccountId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string `json:"cardId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	Installment   *string `json:"installment,omitempty" example:"1/3"`
	// Overridden is set on occurrences whose amount was changed for that date.
	Overridden bool `json:"overridden" example:"false"`
	Refund     bool `json:"refund" example:"false"`
} //@name ProjectionItem
