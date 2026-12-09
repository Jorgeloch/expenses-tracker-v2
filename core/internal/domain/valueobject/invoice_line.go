package valueobject

import (
	"regexp"
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// InstallmentRef is the "k/N" of an invoice row: installment Number of Total.
type InstallmentRef struct {
	Number int
	Total  int
}

// InvoiceLine is one transaction read from a credit-card invoice, as the parser gives it.
// Amount is always positive; Kind says whether it is a purchase, a fee or a refund.
// CardDigits is empty for rows that belong to no card (Pix on credit, interest).
type InvoiceLine struct {
	Bank        string
	Date        time.Time
	Amount      Money
	Description string
	CardDigits  string
	Installment *InstallmentRef
	Kind        ExpenseKind
}

var cardDigitsPattern = regexp.MustCompile(`^[0-9]{4}$`)

// NewInvoiceLine validates a parsed row.
func NewInvoiceLine(l InvoiceLine) (InvoiceLine, error) {
	l.Bank = strings.TrimSpace(l.Bank)
	l.Description = strings.TrimSpace(l.Description)
	l.CardDigits = strings.TrimSpace(l.CardDigits)
	l.Date = DateOf(l.Date)
	switch {
	case l.Bank == "":
		return InvoiceLine{}, domainerr.Validation("invoice row without a bank")
	case l.Date.IsZero():
		return InvoiceLine{}, domainerr.Validation("invoice row without a date")
	case !l.Amount.IsPositive():
		return InvoiceLine{}, domainerr.Validation("invoice row amount must be positive")
	case l.Description == "":
		return InvoiceLine{}, domainerr.Validation("invoice row without a description")
	case l.CardDigits != "" && !cardDigitsPattern.MatchString(l.CardDigits):
		return InvoiceLine{}, domainerr.Validation("invalid card digits %q", l.CardDigits)
	}
	if _, err := ParseExpenseKind(string(l.Kind)); err != nil {
		return InvoiceLine{}, err
	}
	if in := l.Installment; in != nil {
		if in.Number < 1 || in.Total < in.Number {
			return InvoiceLine{}, domainerr.Validation("invalid installment %d/%d", in.Number, in.Total)
		}
		if in.Total == 1 {
			l.Installment = nil // "1/1" is a plain purchase
		}
	}
	return l, nil
}

// InInstallments reports whether the row is one installment of a purchase split in 2+.
func (l InvoiceLine) InInstallments() bool { return l.Installment != nil && l.Installment.Total > 1 }
