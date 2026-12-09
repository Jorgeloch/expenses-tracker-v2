package invoiceimport_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func confirmRequest(id string, rows []int) dto.ConfirmInvoiceImportRequestDTO {
	return dto.ConfirmInvoiceImportRequestDTO{ID: id, Rows: rows}
}

func TestConfirmAddsTheChosenRows(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, card := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	// Latam 1/3, Notebook 3/12 (unknown card) and the IOF fee; not the market or the refund.
	got, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{1, 2, 3}))
	if err != nil || got.Status != "CONFIRMED" {
		t.Fatalf("confirm = %+v, %v", got, err)
	}

	expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All))
	if len(expenses) != 3 {
		t.Fatalf("%d expenses added, want 3", len(expenses))
	}
	byName := map[string]repository.ExpenseWithInstallments{}
	for _, e := range expenses {
		byName[e.Expense.Description] = e
		if e.Expense.Source != vo.SourceInvoice || e.Expense.SourceImportID == nil || e.Expense.SourceImportID.String() != preview.ID {
			t.Errorf("%s isn't linked to the import: %+v", e.Expense.Description, e.Expense)
		}
	}

	latam := byName["Latam Dcp"]
	if latam.Expense.Amount != vo.NewMoney(71052) || len(latam.Installments) != 3 || latam.Installments[0].Competence.String() != "2026-11" || *latam.Expense.CardID != card.ID {
		t.Errorf("latam = %+v", latam)
	}
	notebook := byName["Notebook"]
	if len(notebook.Installments) != 12 || notebook.Installments[2].Competence.String() != "2026-11" || notebook.Installments[0].Competence.String() != "2026-09" {
		t.Errorf("notebook installments start %s, 3rd %s", notebook.Installments[0].Competence, notebook.Installments[2].Competence)
	}
	cards, _ := ts.Rows(f.repos.Cards.ListByBankAccount(ctx, user, a.ID, repository.All))
	if len(cards) != 2 || notebook.Expense.CardID == nil || *notebook.Expense.CardID == card.ID {
		t.Errorf("card 2265 must be created for the notebook: cards %+v", cards)
	}
	if iof := byName["IOF"]; iof.Expense.CardID != nil || iof.Expense.Kind != vo.Fee {
		t.Errorf("iof = %+v", iof.Expense)
	}
}

func TestConfirmErrors(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, nil)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing rows = %v, want validation error", err)
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{99})); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("unknown row = %v, want validation error", err)
	}
	stranger, _ := ts.UserContext(t)
	if _, err := f.confirm.Execute(stranger, confirmRequest(preview.ID, []int{})); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's import = %v, want not found", err)
	}

	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{})); err != nil {
		t.Fatalf("confirm with nothing: %v", err)
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{0})); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("second confirm = %v, want conflict", err)
	}
	if expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All)); len(expenses) != 0 {
		t.Errorf("nothing should be added, got %d", len(expenses))
	}

	queued := f.mustUpload(t, ctx, a.ID.String())
	if _, err := f.confirm.Execute(ctx, confirmRequest(queued, []int{})); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("confirming a queued import = %v, want conflict", err)
	}
}
