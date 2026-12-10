package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// UpdateRecurringExpenseRequestDTO is the input of the UpdateRecurringExpense use case.
// Nil fields are kept. With From (YYYY-MM-DD) the series is split there; without it the
// change is in place, only allowed before the series starts.
//
// Sending `bankAccountId` replaces where the expense is charged: "" means not on a card
// bill, and `cardId` (optional) must belong to that account.
type UpdateRecurringExpenseRequestDTO struct {
	// ID comes from the path and From from the query string.
	ID            string                `json:"-"`
	From          string                `json:"-"`
	Description   *string               `json:"description" example:"Rent" maxLength:"200"`
	Amount        *string               `json:"amount" example:"1950.00"`
	Recurrence    *appdto.RecurrenceDTO `json:"recurrence"`
	BankAccountID *string               `json:"bankAccountId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string               `json:"cardId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
} //@name UpdateRecurringExpenseRequest
