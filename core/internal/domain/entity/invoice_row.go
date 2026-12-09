package entity

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// InvoiceRow is one row of an import preview: an invoice line and how it compares with
// the stored transactions of the bill.
//
// Rows read from the invoice come first, in the invoice's order; EXTRA rows (stored but
// not on the invoice) come after them and describe the stored installment. Position
// identifies the row when confirming.
type InvoiceRow struct {
	Position int
	Line     valueobject.InvoiceLine
	Match    valueobject.MatchStatus
	// CardID is the registered card with Line.CardDigits, when there is one.
	CardID *valueobject.ID
	// MatchedExpenseID is the stored expense a MATCHED or EXTRA row refers to.
	MatchedExpenseID *valueobject.ID
	// MatchedRecurringExpenseID is set instead when the row is an occurrence of a recurring
	// expense charged to the account (a subscription).
	MatchedRecurringExpenseID *valueobject.ID
}
