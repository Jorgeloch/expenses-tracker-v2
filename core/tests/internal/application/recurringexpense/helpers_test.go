package recurringexpense_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	re "github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	create re.CreateRecurringExpense
	list   re.ListRecurringExpenses
	get    re.GetRecurringExpense
	series re.GetRecurringExpenseSeries
	update re.UpdateRecurringExpense
	stop   re.StopRecurringExpense
	delete re.DeleteRecurringExpense
	set    re.SetRecurringExpenseOccurrence
	clear  re.ClearRecurringExpenseOccurrence
}

// newFixture wires the use cases with "today" fixed on 2026-12-08.
func newFixture() fixture {
	r := ts.NewRepositories()
	return fixture{
		repos:  r,
		create: re.CreateRecurringExpense{Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses},
		list:   re.ListRecurringExpenses{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides},
		get:    re.GetRecurringExpense{RecurringExpenses: r.RecurringExpenses},
		series: re.GetRecurringExpenseSeries{RecurringExpenses: r.RecurringExpenses},
		update: re.UpdateRecurringExpense{
			Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses,
			Overrides: r.Overrides, Tx: r.Tx, Clock: ts.FixedClock(2026, 12, 8),
		},
		stop:   re.StopRecurringExpense{RecurringExpenses: r.RecurringExpenses, Tx: r.Tx},
		delete: re.DeleteRecurringExpense{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Tx: r.Tx},
		set:    re.SetRecurringExpenseOccurrence{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides},
		clear:  re.ClearRecurringExpenseOccurrence{RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides},
	}
}

func (f fixture) accountWithCard(t *testing.T, ctx context.Context) (entity.BankAccount, entity.Card) {
	t.Helper()
	user, _ := actor.From(ctx)
	a, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	_ = f.repos.BankAccounts.Create(ctx, a)
	c, _ := entity.NewCard(a, "9420", "")
	_ = f.repos.Cards.Create(ctx, c)
	return a, c
}

// rent is 1800.00 every month on the 10th since January 2026, paid in cash.
func (f fixture) rent(t *testing.T, ctx context.Context) dto.RecurringExpenseDTO {
	t.Helper()
	out, err := f.create.Execute(ctx, dto.CreateRecurringExpenseRequestDTO{
		Description: "Rent", Amount: "1800", Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-01-10"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return out
}

func (f fixture) occurrences(t *testing.T, ctx context.Context, from, to string) []dto.RecurringExpenseOccurrenceDTO {
	t.Helper()
	out, err := ts.Items(f.list.Execute(ctx, dto.ListRecurringExpensesRequestDTO{From: from, To: to}))
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	return out
}
