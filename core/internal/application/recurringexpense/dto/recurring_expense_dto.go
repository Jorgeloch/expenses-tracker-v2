package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// RecurringExpenseDTO is one segment of a recurring expense series. Segments of the same
// series share `seriesId`. When charged to a card bill, `bankAccountId` is set.
type RecurringExpenseDTO struct {
	ID            string               `json:"id" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c05"`
	SeriesID      string               `json:"seriesId" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c05"`
	Description   string               `json:"description" example:"Rent"`
	Amount        string               `json:"amount" example:"1800.00"`
	Recurrence    appdto.RecurrenceDTO `json:"recurrence"`
	BankAccountID *string              `json:"bankAccountId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c01"`
	CardID        *string              `json:"cardId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	// Tags are the series' tags (shared by every segment); always present, possibly empty.
	Tags []appdto.ItemTagDTO `json:"tags"`
} //@name RecurringExpense
