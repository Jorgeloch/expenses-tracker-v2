package expense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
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
