package service_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func newAccount(t *testing.T, closing, due int) entity.BankAccount {
	t.Helper()
	user, _ := valueobject.GenerateID()
	a, err := entity.NewBankAccount(user, "nubank", "", closing, due)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func ym(y int, m time.Month) valueobject.YearMonth { return valueobject.YearMonth{Year: y, Month: m} }

func cents(c int64) valueobject.Money { return valueobject.NewMoney(c) }

func line(bank string, d time.Time, c int64, description, card string, kind valueobject.ExpenseKind, k, n int) valueobject.InvoiceLine {
	l := valueobject.InvoiceLine{Bank: bank, Date: d, Amount: cents(c), Description: description, CardDigits: card, Kind: kind}
	if n > 1 {
		l.Installment = &valueobject.InstallmentRef{Number: k, Total: n}
	}
	return l
}

// projectionFixture is a user's records around November 2026, with a bank account closing
// on the 8th and due on the 15th:
//
//   - salary: 5000.00 monthly on the 5th since January 2026;
//   - freelance: 500.00 every Monday since 2026-11-02; 600.00 on 2026-11-09, skipped on
//     2026-12-14;
//   - a standalone income of 300.00 on 2026-10-20;
//   - rent: 1500.00 monthly on the 10th since October 2026, not charged to the account;
//   - cash: 100.00 on 2026-11-03 and a cash refund of 30.00 on 2026-11-04;
//   - credit: 300.00 in 3× on 2026-11-20 (bills Dec, Jan, Feb) and a refund of 50.00 on
//     2026-11-21 (bill Dec);
//   - a subscription of 39.90 monthly on the 8th since 2026-11-08, charged to the account
//     (the 8th is the closing day, so each one goes to the next month's bill).
type projectionFixture struct {
	account      entity.BankAccount
	data         service.ProjectionData
	salary       entity.Income
	freelance    entity.Income
	subscription entity.RecurringExpense
}

func newProjectionFixture(t *testing.T) projectionFixture {
	t.Helper()
	f := projectionFixture{account: newAccount(t, 8, 15)}
	user := f.account.UserID
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	rule := func(freq valueobject.Frequency, start time.Time) valueobject.Recurrence {
		t.Helper()
		r, err := valueobject.NewRecurrence(freq, 1, start, nil)
		must(err)
		return r
	}

	var err error
	f.salary, err = entity.NewRecurringIncome(user, "Salary", cents(500000), rule(valueobject.Monthly, date(2026, 1, 5)))
	must(err)
	f.freelance, err = entity.NewRecurringIncome(user, "Freelance", cents(50000), rule(valueobject.Weekly, date(2026, 11, 2)))
	must(err)
	bonus := cents(60000)
	raise, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, f.freelance.ID, *f.freelance.Recurrence, date(2026, 11, 9), &bonus, false)
	must(err)
	skip, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, f.freelance.ID, *f.freelance.Recurrence, date(2026, 12, 14), nil, true)
	must(err)
	gift, err := entity.NewStandaloneIncome(user, "Gift", cents(30000), date(2026, 10, 20))
	must(err)

	rent, err := entity.NewRecurringExpense(user, "Rent", cents(150000), rule(valueobject.Monthly, date(2026, 10, 10)), entity.RecurringExpenseCharge{})
	must(err)
	f.subscription, err = entity.NewRecurringExpense(user, "Streaming", cents(3990), rule(valueobject.Monthly, date(2026, 11, 8)),
		entity.RecurringExpenseCharge{Account: &f.account})
	must(err)

	cash, err := entity.NewCashExpense(user, entity.ExpenseDetails{Description: "Market", Amount: cents(10000), Date: date(2026, 11, 3)})
	must(err)
	cashRefund, err := entity.NewCashExpense(user, entity.ExpenseDetails{Description: "Market", Amount: cents(3000), Kind: valueobject.Refund, Date: date(2026, 11, 4)})
	must(err)
	credit := f.credit(t, "Phone", 30000, date(2026, 11, 20), valueobject.Purchase, 3)
	refund := f.credit(t, "Store", 5000, date(2026, 11, 21), valueobject.Refund, 1)

	f.data = service.ProjectionData{
		Accounts: []entity.BankAccount{f.account},
		Expenses: []repository.ExpenseWithInstallments{
			{Expense: cash}, {Expense: cashRefund}, credit, refund,
		},
		Incomes:           []entity.Income{f.salary, f.freelance, gift},
		RecurringExpenses: []entity.RecurringExpense{rent, f.subscription},
		Overrides:         []entity.OccurrenceOverride{raise, skip},
	}
	return f
}

func (f projectionFixture) credit(t *testing.T, description string, c int64, d time.Time, kind valueobject.ExpenseKind, n int) repository.ExpenseWithInstallments {
	t.Helper()
	e, err := entity.NewCreditExpense(f.account, nil, entity.ExpenseDetails{Description: description, Amount: cents(c), Kind: kind, Date: d}, n)
	if err != nil {
		t.Fatal(err)
	}
	installments, err := service.GenerateInstallments(e, f.account)
	if err != nil {
		t.Fatal(err)
	}
	return repository.ExpenseWithInstallments{Expense: e, Installments: installments}
}
