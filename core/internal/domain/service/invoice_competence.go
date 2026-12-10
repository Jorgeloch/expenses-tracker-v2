package service

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ResolveInvoiceCompetence says which bill an invoice is: the requested month when the user
// sent one; otherwise the bill most purchases without installments fall in (the later one
// on a tie). Taking the most common bill rather than the latest purchase's keeps a closing
// day set one day off from moving the whole invoice to the next bill. When every row is an
// installment, row k/N bought on d is on bill InvoiceCompetence(d) + k − 1, and the latest
// of those is used.
func ResolveInvoiceCompetence(account entity.BankAccount, lines []valueobject.InvoiceLine, requested *valueobject.YearMonth) (valueobject.YearMonth, error) {
	if len(lines) == 0 {
		return valueobject.YearMonth{}, errNoTransactions
	}
	if requested != nil {
		return *requested, nil
	}
	votes := map[valueobject.YearMonth]int{}
	var fromInstallments valueobject.YearMonth
	for _, l := range lines {
		if !l.InInstallments() {
			votes[account.InvoiceCompetence(l.Date)]++
			continue
		}
		if c := account.InvoiceCompetence(l.Date).AddMonths(l.Installment.Number - 1); c.After(fromInstallments) {
			fromInstallments = c
		}
	}
	var best valueobject.YearMonth
	for c, n := range votes {
		if n > votes[best] || (n == votes[best] && c.After(best)) {
			best = c
		}
	}
	switch {
	case !best.IsZero():
		return best, nil
	case !fromInstallments.IsZero():
		return fromInstallments, nil
	default:
		return valueobject.YearMonth{}, domainerr.Validation("couldn't tell which bill the invoice is; send its competence (YYYY-MM)")
	}
}
