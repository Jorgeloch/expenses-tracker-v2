package history_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/history"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func monthly(t *testing.T, start time.Time) valueobject.Recurrence {
	t.Helper()
	r, err := valueobject.NewRecurrence(valueobject.Monthly, 1, start, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestMaxMonthsAhead(t *testing.T) {
	if history.MaxMonthsAhead != 11 {
		t.Errorf("MaxMonthsAhead = %d", history.MaxMonthsAhead)
	}
}

func TestLoaderLoadsTheHistoryUpToTheEndOfTheMonth(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	ctx2, you := ts.UserContext(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	account, err := entity.NewBankAccount(me, "nubank", "", 8, 15)
	must(err)
	must(r.BankAccounts.Create(ctx, account))
	theirs, err := entity.NewBankAccount(you, "nubank", "", 8, 15)
	must(err)
	must(r.BankAccounts.Create(ctx2, theirs))

	credit, err := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{Description: "Phone", Amount: valueobject.NewMoney(30000), Date: day(2026, 11, 20)}, 3)
	must(err)
	installments, err := service.GenerateInstallments(credit, account)
	must(err)
	must(r.Expenses.Create(ctx, credit, installments))
	late, err := entity.NewCashExpense(me, entity.ExpenseDetails{Description: "Later", Amount: valueobject.NewMoney(100), Date: day(2027, 1, 1)})
	must(err)
	must(r.Expenses.Create(ctx, late, nil))
	other, err := entity.NewCashExpense(you, entity.ExpenseDetails{Description: "Theirs", Amount: valueobject.NewMoney(100), Date: day(2026, 11, 1)})
	must(err)
	must(r.Expenses.Create(ctx2, other, nil))

	salary, err := entity.NewRecurringIncome(me, "Salary", valueobject.NewMoney(500000), monthly(t, day(2026, 1, 5)))
	must(err)
	must(r.Incomes.Create(ctx, salary))
	rent, err := entity.NewRecurringExpense(me, "Rent", valueobject.NewMoney(150000), monthly(t, day(2026, 10, 10)), entity.RecurringExpenseCharge{})
	must(err)
	must(r.RecurringExpenses.Create(ctx, rent))
	future, err := entity.NewRecurringExpense(me, "Gym", valueobject.NewMoney(9000), monthly(t, day(2027, 3, 1)), entity.RecurringExpenseCharge{})
	must(err)
	must(r.RecurringExpenses.Create(ctx, future))

	skip, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, salary.ID, *salary.Recurrence, day(2026, 3, 5), nil, true)
	must(err)
	must(r.Overrides.Save(ctx, skip))
	raise := valueobject.NewMoney(160000)
	bump, err := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, rent.ID, rent.Recurrence, day(2026, 11, 10), &raise, false)
	must(err)
	must(r.Overrides.Save(ctx, bump))

	loader := ts.NewHistory(r)
	data, err := loader.Load(ctx, me, valueobject.YearMonth{Year: 2026, Month: time.December})
	must(err)

	if len(data.Accounts) != 1 || data.Accounts[0].ID != account.ID {
		t.Errorf("accounts: %+v", data.Accounts)
	}
	if len(data.Expenses) != 1 || data.Expenses[0].Expense.ID != credit.ID || len(data.Expenses[0].Installments) != 3 {
		t.Errorf("expenses (the later one and another user's are out): %+v", data.Expenses)
	}
	if len(data.Incomes) != 1 {
		t.Errorf("incomes: %+v", data.Incomes)
	}
	if len(data.RecurringExpenses) != 1 || data.RecurringExpenses[0].ID != rent.ID {
		t.Errorf("recurring expenses (the one starting later is out): %+v", data.RecurringExpenses)
	}
	if len(data.Overrides) != 2 {
		t.Errorf("overrides of both parents: %+v", data.Overrides)
	}
}

func TestLoaderWithoutDataIsEmpty(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	data, err := ts.NewHistory(r).Load(ctx, me, valueobject.YearMonth{Year: 2026, Month: time.December})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Accounts)+len(data.Expenses)+len(data.Incomes)+len(data.RecurringExpenses)+len(data.Overrides) != 0 {
		t.Errorf("not empty: %+v", data)
	}
}
