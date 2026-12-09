package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
)

// ConfirmInvoiceImport approves a preview: in one transaction it adds the chosen rows as
// INVOICE expenses (creating the cards that aren't registered yet) and marks the import
// CONFIRMED. An import can only be confirmed once.
type ConfirmInvoiceImport struct {
	Imports  repository.IInvoiceImportRepository
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Expenses repository.IExpenseRepository
	Hub      application.ProgressHub
	Tx       application.TxManager
}

// Execute confirms the import with the rows at the given positions.
func (uc ConfirmInvoiceImport) Execute(ctx context.Context, in dto.ConfirmInvoiceImportRequestDTO) (dto.InvoiceImportDTO, error) {
	if in.Rows == nil {
		return dto.InvoiceImportDTO{}, domainerr.Validation("rows is required; send [] to add nothing")
	}
	var confirmed entity.InvoiceImport
	err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		imp, err := findImport(ctx, uc.Imports, in.ID)
		if err != nil {
			return err
		}
		chosen, err := imp.Confirm(in.Rows)
		if err != nil {
			return err
		}
		// Saved first: a concurrent confirmation waits on the row and then fails, so the
		// rows can't be added twice.
		if err := uc.Imports.Update(ctx, imp); err != nil {
			return err
		}
		if err := uc.addRows(ctx, imp, chosen); err != nil {
			return err
		}
		confirmed = imp
		return nil
	})
	if err != nil {
		return dto.InvoiceImportDTO{}, err
	}
	uc.Hub.Publish(progressOf(confirmed))
	return toInvoiceImportDTO(confirmed), nil
}

func (uc ConfirmInvoiceImport) addRows(ctx context.Context, imp entity.InvoiceImport, rows []entity.InvoiceRow) error {
	if len(rows) == 0 {
		return nil
	}
	account, err := uc.Accounts.FindByID(ctx, imp.UserID, imp.BankAccountID)
	if err != nil {
		return err
	}
	existing, err := uc.Cards.ListByBankAccount(ctx, imp.UserID, account.ID, repository.All)
	if err != nil {
		return err
	}
	cards := make(map[string]entity.Card, len(existing.Items))
	for _, c := range existing.Items {
		cards[c.LastDigits] = c
	}

	for _, row := range rows {
		var card *entity.Card
		if digits := row.Line.CardDigits; digits != "" {
			c, ok := cards[digits]
			if !ok {
				if c, err = entity.NewCard(account, digits, ""); err != nil {
					return err
				}
				if err := uc.Cards.Create(ctx, c); err != nil {
					return err
				}
				cards[digits] = c
			}
			card = &c
		}
		expense, installments, err := service.ExpenseFromInvoiceRow(account, card, row, *imp.Competence, imp.ID)
		if err != nil {
			return err
		}
		if err := uc.Expenses.Create(ctx, expense, installments); err != nil {
			return err
		}
	}
	return nil
}
