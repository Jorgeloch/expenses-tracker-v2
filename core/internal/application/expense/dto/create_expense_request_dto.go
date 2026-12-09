package dto

// CreateExpenseRequestDTO is the input of the CreateExpense use case.
//
// CREDIT expenses need `bankAccountId` and may have a `cardId` of that account and
// `installments` (default 1). CASH expenses have none of the three.
type CreateExpenseRequestDTO struct {
	Description   string  `json:"description" example:"Notebook" maxLength:"200" validate:"required"`
	Amount        string  `json:"amount" example:"100.00" validate:"required"`
	Method        string  `json:"method" enums:"CASH,CREDIT" example:"CREDIT" validate:"required"`
	Kind          string  `json:"kind" enums:"PURCHASE,FEE,REFUND" example:"PURCHASE"`
	Date          string  `json:"date" format:"date" example:"2026-11-20" validate:"required"`
	BankAccountID *string `json:"bankAccountId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string `json:"cardId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	Installments  *int    `json:"installments" example:"3" minimum:"1" maximum:"72"`
} //@name CreateExpenseRequest
