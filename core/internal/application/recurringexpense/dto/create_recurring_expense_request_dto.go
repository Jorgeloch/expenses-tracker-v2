package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// CreateRecurringExpenseRequestDTO is the input of the CreateRecurringExpense use case.
// `cardId` needs `bankAccountId` (the card's account).
type CreateRecurringExpenseRequestDTO struct {
	Description   string               `json:"description" example:"Rent" maxLength:"200" validate:"required"`
	Amount        string               `json:"amount" example:"1800.00" validate:"required"`
	Recurrence    appdto.RecurrenceDTO `json:"recurrence" validate:"required"`
	BankAccountID *string              `json:"bankAccountId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string              `json:"cardId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
} //@name CreateRecurringExpenseRequest
