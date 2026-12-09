package bankaccount_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteBankAccountCascadesToCards(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	account, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, a.ID))
	card, _ := entity.NewCard(account, "9420", "")
	_ = f.repos.Cards.Create(ctx, card)

	if err := f.delete.Execute(ctx, a.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := f.get.Execute(ctx, a.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted account still visible: %v", err)
	}
	if deleted := f.repos.Cards.Deleted(func(c entity.Card) bool { return c.ID == card.ID }); len(deleted) != 1 {
		t.Error("the account's cards must be soft-deleted with it")
	}
}

func TestDeleteBankAccountWithExpensesConflicts(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.mustCreate(t, ctx)
	account, _ := f.repos.BankAccounts.FindByID(ctx, user, ts.MustID(t, a.ID))
	expense, _ := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{
		Description: "X", Amount: valueobject.NewMoney(100), Date: ts.FixedClock(2026, 11, 1)(),
	}, 1)
	_ = f.repos.Expenses.Create(ctx, expense, nil)

	if err := f.delete.Execute(ctx, a.ID); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("delete with expenses = %v, want conflict", err)
	}
	if _, err := f.get.Execute(ctx, a.ID); err != nil {
		t.Errorf("the account must survive a refused delete: %v", err)
	}
}
