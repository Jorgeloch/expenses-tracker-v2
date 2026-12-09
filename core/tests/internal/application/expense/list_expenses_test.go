package expense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListExpenses(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, _ := f.accountWithCard(t, ctx)
	for _, in := range []dto.CreateExpenseRequestDTO{
		{Description: "Oct cash", Amount: "1", Method: "CASH", Date: "2026-10-15"},
		{Description: "Nov credit", Amount: "2", Method: "CREDIT", Date: "2026-11-15", BankAccountID: ts.Ptr(a.ID.String())},
		{Description: "Dec cash", Amount: "3", Method: "CASH", Date: "2026-12-15"},
	} {
		if _, err := f.create.Execute(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	other, _ := ts.UserContext(t)
	_, _ = f.create.Execute(other, dto.CreateExpenseRequestDTO{Description: "Not mine", Amount: "9", Method: "CASH", Date: "2026-11-01"})

	all, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{}))
	if len(all) != 3 || all[0].Description != "Dec cash" {
		t.Errorf("all = %+v (newest first, own only)", all)
	}
	if got, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{From: "2026-11-01", To: "2026-12-31"})); len(got) != 2 {
		t.Errorf("date range = %d expenses, want 2", len(got))
	}
	if got, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{BankAccountID: a.ID.String()})); len(got) != 1 || got[0].Description != "Nov credit" {
		t.Errorf("by account = %+v", got)
	}
	if got, err := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{BankAccountID: "nope"})); err != nil || len(got) != 0 {
		t.Errorf("unknown account = %+v, %v; want empty", got, err)
	}
	if _, err := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{From: "2026-12-01", To: "2026-11-01"})); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("inverted range = %v, want validation error", err)
	}
}
