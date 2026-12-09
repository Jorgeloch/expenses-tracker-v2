package service

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ExpenseFromInvoiceRow builds the credit expense (with its installments) that adds an
// invoice row to the account, for the import importID of bill competence.
//
// A row k/N becomes the whole purchase: N installments of the row's amount, the k-th on
// this bill, so the next invoices' k+1/N … N/N rows match instead of being added again.
// Any other row is a single installment on this bill.
func ExpenseFromInvoiceRow(account entity.BankAccount, card *entity.Card, row entity.InvoiceRow, competence valueobject.YearMonth, importID valueobject.ID) (entity.Expense, []entity.Installment, error) {
	l := row.Line
	details := entity.ExpenseDetails{
		Description: InvoiceRowDescription(l),
		Amount:      InvoiceRowAmount(l),
		Kind:        l.Kind,
		Source:      valueobject.SourceInvoice,
		Date:        l.Date,
	}
	count, first := 1, competence
	if l.InInstallments() {
		count = l.Installment.Total
		first = competence.AddMonths(-(l.Installment.Number - 1))
	}

	e, err := entity.NewCreditExpense(account, card, details, count)
	if err != nil {
		return entity.Expense{}, nil, err
	}
	e.SourceImportID = &importID
	installments, err := GenerateInstallmentsFrom(e, first)
	if err != nil {
		return entity.Expense{}, nil, err
	}
	return e, installments, nil
}

// InvoiceRowAmount is the total of the expense an invoice row becomes: the row's amount, or
// for a k/N row the whole purchase (N times the installment). The invoice import preview
// and the confirmation use it, so suggestions are computed for the same expense.
func InvoiceRowAmount(l valueobject.InvoiceLine) valueobject.Money {
	if l.InInstallments() {
		return l.Amount.MulInt(int64(l.Installment.Total))
	}
	return l.Amount
}

// InvoiceRowDescription is the description of the expense an invoice row becomes: the
// row's description, cut to the length expenses allow.
func InvoiceRowDescription(l valueobject.InvoiceLine) string {
	if r := []rune(l.Description); len(r) > entity.MaxDescriptionLength {
		return string(r[:entity.MaxDescriptionLength])
	}
	return l.Description
}
