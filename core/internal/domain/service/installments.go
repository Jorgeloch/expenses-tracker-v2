// Package service holds domain services: pure functions over several entities, with no I/O.
package service

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GenerateInstallments splits a credit expense into its installments, one per month
// starting from the bill the purchase falls in (account.InvoiceCompetence). Leftover cents
// go to the first installments. Cash expenses have no installments.
func GenerateInstallments(e entity.Expense, account entity.BankAccount) ([]entity.Installment, error) {
	if e.Method != valueobject.Credit {
		return nil, nil
	}
	if e.BankAccountID == nil || *e.BankAccountID != account.ID {
		return nil, domainerr.Validation("the expense isn't charged to this bank account")
	}
	return GenerateInstallmentsFrom(e, account.InvoiceCompetence(e.Date))
}

// GenerateInstallmentsFrom splits a credit expense into installments with consecutive
// competences starting at first. Imports use it, since the invoice says which bill each
// installment is on.
func GenerateInstallmentsFrom(e entity.Expense, first valueobject.YearMonth) ([]entity.Installment, error) {
	if e.Method != valueobject.Credit {
		return nil, nil
	}
	amounts, err := e.Amount.Split(e.InstallmentCount)
	if err != nil {
		return nil, err
	}
	installments := make([]entity.Installment, len(amounts))
	for i, amount := range amounts {
		id, err := valueobject.GenerateID()
		if err != nil {
			return nil, err
		}
		installments[i] = entity.Installment{
			ID:         id,
			ExpenseID:  e.ID,
			Number:     i + 1,
			Total:      len(amounts),
			Amount:     amount,
			Competence: first.AddMonths(i),
		}
	}
	return installments, nil
}
