package projection_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetProjectionMonth(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	accountID := f.seed(t, ctx)

	got, err := f.month.Execute(ctx, "2027-01")
	if err != nil {
		t.Fatal(err)
	}
	s := got.Summary
	if s.Competence != "2027-01" || s.Income != "5000.00" || s.Expenses != "1639.90" || s.PreviousBalance != "30400.00" {
		t.Errorf("summary = %+v", s)
	}

	kinds := map[string]int{}
	var sum valueobject.Money
	for _, it := range got.Items {
		kinds[it.Kind]++
		amount, err := valueobject.ParseMoney(it.Amount)
		if err != nil {
			t.Fatal(err)
		}
		sum = sum.Add(amount)
		if it.Kind == "INSTALLMENT" && (it.Installment == nil || *it.Installment != "1/3" || it.Amount != "-100.00" || *it.BankAccountID != accountID) {
			t.Errorf("installment = %+v", it)
		}
		if it.Description == "Streaming" && (it.Date != "2026-12-10" || it.BankAccountID == nil) {
			t.Errorf("the streaming charge of Dec 10 is on the January bill: %+v", it)
		}
	}
	if kinds["RECURRING_INCOME"] != 1 || kinds["INSTALLMENT"] != 1 || kinds["RECURRING_EXPENSE"] != 2 || len(got.Items) != 4 {
		t.Errorf("items = %+v", got.Items)
	}
	if sum.String() != "3360.10" {
		t.Errorf("items add up to %s, want income − expenses = 3360.10", sum)
	}
	for i := 1; i < len(got.Items); i++ {
		if got.Items[i].Date < got.Items[i-1].Date {
			t.Errorf("items out of date order: %+v", got.Items)
		}
	}
}

func TestGetProjectionMonthBounds(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.seed(t, ctx)

	got, err := f.month.Execute(ctx, "2020-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 0 || got.Summary.Balance != "0.00" || got.Summary.Status != "PAST" {
		t.Errorf("a month before the first record = %+v", got)
	}
	if _, err := f.month.Execute(ctx, "2027-11"); err != nil {
		t.Errorf("the last month can be projected: %v", err)
	}
	for _, m := range []string{"2027-12", "2026-13", "dec"} {
		if _, err := f.month.Execute(ctx, m); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: %v", m, err)
		}
	}
}
