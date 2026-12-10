package expense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteExpense(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "X", Amount: "1", Method: "CASH", Date: "2026-11-01"})

	if err := f.delete.Execute(ctx, e.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := f.get.Execute(ctx, e.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted expense still visible: %v", err)
	}
	deleted := f.repos.Expenses.Deleted(func(x repository.ExpenseWithInstallments) bool { return x.Expense.ID.String() == e.ID })
	if len(deleted) != 1 {
		t.Error("the expense must be soft-deleted, not removed")
	}
}

func TestDeleteExpenseRemovesItsTags(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	f.rule(t, ctx, "uber", f.tag(t, ctx, "Transport", false))
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "uber", Amount: "1", Method: "CASH", Date: "2026-11-01"})
	if len(e.Tags) != 1 {
		t.Fatalf("setup: %+v", e.Tags)
	}
	if err := f.delete.Execute(ctx, e.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := f.repos.TagAssignments.ListByItems(ctx, user, valueobject.TaggedExpense, []valueobject.ID{ts.MustID(t, e.ID)})
	if len(got) != 0 {
		t.Errorf("%d assignments left after deleting the expense", len(got))
	}
	// Deleting an expense is not removing a tag by hand.
	if d, _ := f.repos.TagAssignments.ListDismissed(ctx, user, valueobject.TaggedExpense, []valueobject.ID{ts.MustID(t, e.ID)}); len(d) != 0 {
		t.Errorf("nothing should be dismissed: %+v", d)
	}
	// Another user's delete must not touch the tags.
	other, _ := ts.UserContext(t)
	e2, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "uber", Amount: "1", Method: "CASH", Date: "2026-11-01"})
	if err := f.delete.Execute(other, e2.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Fatalf("another user's delete = %v", err)
	}
	if got, _ := f.get.Execute(ctx, e2.ID); len(got.Tags) != 1 {
		t.Errorf("the tags of an expense another user tried to delete = %+v", got.Tags)
	}
}
