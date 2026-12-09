package projection_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount"
	accountdto "github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	expensedto "github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	incomedto "github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	recurringdto "github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos *ts.Repositories
	get   projection.GetProjection
	month projection.GetProjectionMonth
}

// newFixture wires the use cases with "today" fixed on 2026-12-08.
func newFixture() fixture {
	r := ts.NewRepositories()
	clock := ts.FixedClock(2026, 12, 8)
	return fixture{
		repos: r,
		get: projection.GetProjection{
			Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
			RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Clock: clock,
		},
		month: projection.GetProjectionMonth{
			Accounts: r.BankAccounts, Expenses: r.Expenses, Incomes: r.Incomes,
			RecurringExpenses: r.RecurringExpenses, Overrides: r.Overrides, Clock: clock,
		},
	}
}

// seed records, through the real use cases, a user's data:
//
//   - a Nubank account closing on the 8th, due on the 15th;
//   - salary: 5000.00 monthly on the 5th since June 2026 (the first record);
//   - rent: 1500.00 monthly on the 10th since October 2026, not on the account;
//   - cash: 100.00 on 2026-12-03;
//   - phone: 300.00 in 3× on 2026-12-20, on the bills of Jan, Feb and Mar 2027;
//   - streaming: 39.90 monthly on the 10th since 2026-12-10, on the account (bill of the
//     next month).
//
// It returns the account ID.
func (f fixture) seed(t *testing.T, ctx context.Context) string {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	account, err := bankaccount.CreateBankAccount{Accounts: f.repos.BankAccounts, Banks: f.repos.Banks}.Execute(ctx,
		accountdto.CreateBankAccountRequestDTO{BankCode: "nubank", Nickname: "PJ", ClosingDay: 8, DueDay: 15})
	must(err)

	tagger := ts.NewTagger(f.repos)
	incomes := income.CreateIncome{Incomes: f.repos.Incomes, Tagger: tagger, Tx: f.repos.Tx}
	_, err = incomes.Execute(ctx, incomedto.CreateIncomeRequestDTO{
		Description: "Salary", Amount: "5000.00", Recurring: true,
		Recurrence: &appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-06-05"},
	})
	must(err)

	recurring := recurringexpense.CreateRecurringExpense{Accounts: f.repos.BankAccounts, Cards: f.repos.Cards, RecurringExpenses: f.repos.RecurringExpenses, Tagger: tagger, Tx: f.repos.Tx}
	_, err = recurring.Execute(ctx, recurringdto.CreateRecurringExpenseRequestDTO{
		Description: "Rent", Amount: "1500.00",
		Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-10-10"},
	})
	must(err)
	_, err = recurring.Execute(ctx, recurringdto.CreateRecurringExpenseRequestDTO{
		Description: "Streaming", Amount: "39.90", BankAccountID: &account.ID,
		Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-12-10"},
	})
	must(err)

	expenses := expense.CreateExpense{Accounts: f.repos.BankAccounts, Cards: f.repos.Cards, Expenses: f.repos.Expenses, Tagger: tagger, Tx: f.repos.Tx}
	_, err = expenses.Execute(ctx, expensedto.CreateExpenseRequestDTO{Description: "Market", Amount: "100.00", Method: "CASH", Date: "2026-12-03"})
	must(err)
	_, err = expenses.Execute(ctx, expensedto.CreateExpenseRequestDTO{
		Description: "Phone", Amount: "300.00", Method: "CREDIT", Date: "2026-12-20",
		BankAccountID: &account.ID, Installments: ts.Ptr(3),
	})
	must(err)
	return account.ID
}
