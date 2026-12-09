package service_test

import (
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestProject(t *testing.T) {
	f := newProjectionFixture(t)
	items := service.ProjectionItems(f.data, ym(2026, time.December))
	order := []valueobject.ID{f.account.ID}
	today := date(2026, 11, 15)

	got := service.Project(items, order, ym(2026, time.November), ym(2026, time.December), today)
	if len(got) != 2 {
		t.Fatalf("got %d months, want 2", len(got))
	}
	nov, dec := got[0], got[1]

	// Before November: 10 salaries, the gift and October's rent.
	checkMoney(t, "Nov previous balance", nov.PreviousBalance, 10*500000+30000-150000)
	checkMoney(t, "Nov income", nov.Income, 500000+4*50000+60000)
	checkMoney(t, "Nov recurring income", nov.Breakdown.RecurringIncome, 500000+4*50000+60000)
	checkMoney(t, "Nov expenses", nov.Expenses, 150000+10000-3000)
	checkMoney(t, "Nov cash", nov.Breakdown.Cash, 10000-3000)
	checkMoney(t, "Nov recurring", nov.Breakdown.Recurring, 150000)
	checkMoney(t, "Nov refunds", nov.Breakdown.Refunds, 3000)
	checkMoney(t, "Nov balance", nov.Balance, 4880000+760000-157000)
	if len(nov.Breakdown.Bills) != 0 {
		t.Errorf("no bill is due in November: %+v", nov.Breakdown.Bills)
	}

	checkMoney(t, "Dec previous balance", dec.PreviousBalance, nov.Balance.Cents)
	checkMoney(t, "Dec income", dec.Income, 500000+3*50000)
	checkMoney(t, "Dec expenses", dec.Expenses, 150000+10000+3990-5000)
	checkMoney(t, "Dec refunds", dec.Breakdown.Refunds, 5000)
	if len(dec.Breakdown.Bills) != 1 || dec.Breakdown.Bills[0].BankAccountID != f.account.ID {
		t.Fatalf("December bills = %+v", dec.Breakdown.Bills)
	}
	checkMoney(t, "Dec bill", dec.Breakdown.Bills[0].Total, 10000+3990-5000)
	checkMoney(t, "Dec balance", dec.Balance, dec.PreviousBalance.Cents+650000-158990)

	if nov.Status != valueobject.CurrentMonth || dec.Status != valueobject.FutureMonth {
		t.Errorf("statuses = %s, %s", nov.Status, dec.Status)
	}

	for _, s := range got {
		parts := s.Breakdown.Cash.Add(s.Breakdown.Recurring)
		for _, b := range s.Breakdown.Bills {
			parts = parts.Add(b.Total)
		}
		if parts != s.Expenses {
			t.Errorf("%s: the breakdown adds up to %s, expenses are %s", s.Competence, parts, s.Expenses)
		}
		if s.Breakdown.StandaloneIncome.Add(s.Breakdown.RecurringIncome) != s.Income {
			t.Errorf("%s: income breakdown doesn't add up", s.Competence)
		}
	}

	// A page starting in December carries the same balance in.
	page := service.Project(items, order, ym(2026, time.December), ym(2026, time.December), today)
	if page[0].PreviousBalance != dec.PreviousBalance {
		t.Errorf("a later page starts from %s, want %s", page[0].PreviousBalance, dec.PreviousBalance)
	}
}

func TestProjectBeforeTheFirstRecordAndNegativeBalances(t *testing.T) {
	account := newAccount(t, 8, 15)
	e, err := entity.NewCashExpense(account.UserID, entity.ExpenseDetails{Description: "Market", Amount: cents(1000), Date: date(2026, 3, 10)})
	if err != nil {
		t.Fatal(err)
	}
	f := projectionFixture{account: account}
	items := service.ProjectionItems(service.ProjectionData{Expenses: append(f.data.Expenses, expenseOnly(e))}, ym(2026, time.April))
	got := service.Project(items, nil, ym(2026, time.January), ym(2026, time.April), date(2026, 3, 1))

	for i, want := range []int64{0, 0, -1000, -1000} {
		checkMoney(t, got[i].Competence.String()+" balance", got[i].Balance, want)
	}
	if got[0].Status != valueobject.PastMonth || got[2].Status != valueobject.CurrentMonth {
		t.Errorf("statuses = %s, %s", got[0].Status, got[2].Status)
	}
	if service.Project(items, nil, ym(2026, time.May), ym(2026, time.April), date(2026, 3, 1)) != nil {
		t.Error("an empty range gives no months")
	}
}

func TestProjectListsBillsOfUnorderedAccounts(t *testing.T) {
	f := newProjectionFixture(t)
	items := service.ProjectionItems(f.data, ym(2026, time.December))
	got := service.Project(items, nil, ym(2026, time.December), ym(2026, time.December), date(2026, 11, 15))
	if len(got[0].Breakdown.Bills) != 1 || got[0].Breakdown.Bills[0].BankAccountID != f.account.ID {
		t.Errorf("bills = %+v", got[0].Breakdown.Bills)
	}
}

func checkMoney(t *testing.T, what string, got valueobject.Money, want int64) {
	t.Helper()
	if got.Cents != want {
		t.Errorf("%s = %s, want %s", what, got, valueobject.NewMoney(want))
	}
}

func expenseOnly(e entity.Expense) repository.ExpenseWithInstallments {
	return repository.ExpenseWithInstallments{Expense: e}
}
