package valueobject

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"

// PaymentMethod says how an expense was paid. CREDIT expenses go to a credit-card bill and
// are split into installments; CASH expenses (cash, debit, Pix) leave the account at once.
type PaymentMethod string

const (
	Cash   PaymentMethod = "CASH"
	Credit PaymentMethod = "CREDIT"
)

// ParsePaymentMethod validates a payment method name.
func ParsePaymentMethod(s string) (PaymentMethod, error) {
	m := PaymentMethod(s)
	switch m {
	case Cash, Credit:
		return m, nil
	default:
		return "", domainerr.Validation("invalid payment method %q: use CASH or CREDIT", s)
	}
}
