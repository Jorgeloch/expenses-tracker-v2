package valueobject

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"

// ExpenseKind is what an expense row is. The values match the invoice CSV `type` column:
// compra → PURCHASE, encargo → FEE (interest, IOF), estorno → REFUND.
type ExpenseKind string

const (
	Purchase ExpenseKind = "PURCHASE"
	Fee      ExpenseKind = "FEE"
	// Refund amounts are stored positive and count negatively in totals and projections.
	Refund ExpenseKind = "REFUND"
)

// ParseExpenseKind validates an expense kind name.
func ParseExpenseKind(s string) (ExpenseKind, error) {
	k := ExpenseKind(s)
	switch k {
	case Purchase, Fee, Refund:
		return k, nil
	default:
		return "", domainerr.Validation("invalid expense kind %q: use PURCHASE, FEE or REFUND", s)
	}
}
