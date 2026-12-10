package invoiceimport

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
)

// ConfirmInvoiceImport approves a preview: in one transaction it adds the chosen rows as
// INVOICE expenses (creating the cards that aren't registered yet) and marks the import
// CONFIRMED. An import can only be confirmed once.
//
// Each row can carry its own tags: left out, the tag rules tag the new expense (all those
// rows in one go, so the rules are listed once); given, even empty, the expense gets exactly
// those tags as manual ones. Bad tags are refused before anything is written.
type ConfirmInvoiceImport struct {
	Imports  repository.IInvoiceImportRepository
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Expenses repository.IExpenseRepository
	Tagger   tagging.Tagger
	Hub      application.ProgressHub
	Tx       application.TxManager
}

// Execute confirms the import with the rows at the given positions.
func (uc ConfirmInvoiceImport) Execute(ctx context.Context, in dto.ConfirmInvoiceImportRequestDTO) (dto.InvoiceImportDTO, error) {
	if in.Rows == nil {
		return dto.InvoiceImportDTO{}, domainerr.Validation("rows is required: choose at least one row to add")
	}
	var confirmed entity.InvoiceImport
	err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		imp, err := findImport(ctx, uc.Imports, in.ID)
		if err != nil {
			return err
		}
		positions := make([]int, len(in.Rows))
		for i, r := range in.Rows {
			positions[i] = r.Position
		}
		chosen, err := imp.Confirm(positions)
		if err != nil {
			return err
		}
		// Checked after Confirm, so a missing or already confirmed import is still a 404 or
		// 409; the transaction then rolls back the status Confirm set in memory.
		if len(chosen) == 0 {
			return domainerr.Validation("choose at least one row to add")
		}
		explicit := make(map[int][]appdto.TagRefDTO, len(in.Rows))
		for _, r := range in.Rows {
			if r.Tags != nil {
				explicit[r.Position] = *r.Tags
			}
		}
		if err := uc.checkTags(ctx, imp, chosen, explicit); err != nil {
			return err
		}
		// Saved first: a concurrent confirmation waits on the row and then fails, so the
		// rows can't be added twice.
		if err := uc.Imports.Update(ctx, imp); err != nil {
			return err
		}
		if err := uc.addRows(ctx, imp, chosen, explicit); err != nil {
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

// checkTags validates the explicit tags of every chosen row against the expense it would
// create, before anything is written.
func (uc ConfirmInvoiceImport) checkTags(ctx context.Context, imp entity.InvoiceImport, rows []entity.InvoiceRow, explicit map[int][]appdto.TagRefDTO) error {
	for _, row := range rows {
		if refs, ok := explicit[row.Position]; ok {
			if err := uc.Tagger.CheckRefs(ctx, imp.UserID, invoiceRowItem(imp.BankAccountID, row), refs); err != nil {
				return err
			}
		}
	}
	return nil
}

func (uc ConfirmInvoiceImport) addRows(ctx context.Context, imp entity.InvoiceImport, rows []entity.InvoiceRow, explicit map[int][]appdto.TagRefDTO) error {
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

	var ruled []tagging.Item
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
		if refs, ok := explicit[row.Position]; ok {
			if _, err := uc.Tagger.Set(ctx, imp.UserID, tagging.ExpenseItem(expense), refs); err != nil {
				return err
			}
			continue
		}
		ruled = append(ruled, tagging.ExpenseItem(expense))
	}
	// One refresh for every row without explicit tags: the rules are listed once.
	_, err = uc.Tagger.Refresh(ctx, imp.UserID, ruled)
	return err
}
