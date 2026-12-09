package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// RecurringExpenseOccurrenceDTO is one occurrence of a recurring expense in a range, after
// its overrides.
type RecurringExpenseOccurrenceDTO struct {
	RecurringExpenseID string  `json:"recurringExpenseId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c05"`
	SeriesID           string  `json:"seriesId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c05"`
	Description        string  `json:"description" example:"Rent"`
	Date               string  `json:"date" format:"date" example:"2026-12-10"`
	Amount             string  `json:"amount" example:"1800.00"`
	BankAccountID      *string `json:"bankAccountId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID             *string `json:"cardId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	// Overridden is true when this occurrence's amount was changed on its own.
	Overridden bool `json:"overridden" example:"false"`
	// Tags are the series' tags; always present, possibly empty.
	Tags []appdto.ItemTagDTO `json:"tags"`
} //@name RecurringExpenseOccurrence
