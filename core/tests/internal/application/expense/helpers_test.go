package expense_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	create expense.CreateExpense
	list   expense.ListExpenses
	get    expense.GetExpense
	delete expense.DeleteExpense
}

func newFixture() fixture {
	r := ts.NewRepositories()
	return fixture{
		repos:  r,
		create: expense.CreateExpense{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tx: r.Tx},
		list:   expense.ListExpenses{Expenses: r.Expenses},
		get:    expense.GetExpense{Expenses: r.Expenses},
		delete: expense.DeleteExpense{Expenses: r.Expenses, Tx: r.Tx},
	}
}

// accountWithCard stores a Nubank-like account (closes on the 1st, due on the 9th) with a
// card for the context's user.
func (f fixture) accountWithCard(t *testing.T, ctx context.Context) (entity.BankAccount, entity.Card) {
	t.Helper()
	user, _ := actor.From(ctx)
	a, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	_ = f.repos.BankAccounts.Create(ctx, a)
	c, _ := entity.NewCard(a, "9420", "")
	_ = f.repos.Cards.Create(ctx, c)
	return a, c
}
