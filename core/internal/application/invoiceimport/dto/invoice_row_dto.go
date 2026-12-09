package dto

import appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

// InvoiceRowDTO is a row of an import preview. Send the `position` of MISSING and
// UNKNOWN_CARD rows to confirm them.
type InvoiceRowDTO struct {
	Position    int    `json:"position" example:"3"`
	Date        string `json:"date" format:"date" example:"2026-10-12"`
	Amount      string `json:"amount" example:"236.84"`
	Description string `json:"description" example:"Latam Dcp"`
	// CardDigits is empty for rows that belong to no card (Pix on credit, interest).
	CardDigits  *string `json:"cardDigits,omitempty" example:"9420"`
	Installment *string `json:"installment,omitempty" example:"1/3"`
	Kind        string  `json:"kind" enums:"PURCHASE,FEE,REFUND" example:"PURCHASE"`
	Match       string  `json:"match" enums:"MATCHED,MISSING,UNKNOWN_CARD,EXTRA" example:"MISSING"`
	CardID      *string `json:"cardId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c02"`
	// ExpenseID is the stored expense of MATCHED and EXTRA rows.
	ExpenseID *string `json:"expenseId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c03"`
	// RecurringExpenseID is set instead of expenseId when the row is a charge of a recurring
	// expense of the account (a subscription): it is already counted, so it can't be added.
	RecurringExpenseID *string `json:"recurringExpenseId,omitempty" example:"0193a5c2-7d4e-7b1a-9f3c-2b8e4d6a1c04"`
	// SuggestedTags are the tags the tag rules would give the expense if this MISSING or
	// UNKNOWN_CARD row were added now; computed on each read, never stored.
	SuggestedTags []appdto.ItemTagDTO `json:"suggestedTags,omitempty"`
} //@name InvoiceRow
