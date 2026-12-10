package expense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetExpenseIsScopedToTheUser(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "X", Amount: "1", Method: "CASH", Date: "2026-11-01"})

	if got, err := f.get.Execute(ctx, e.ID); err != nil || got.ID != e.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	other, _ := ts.UserContext(t)
	if _, err := f.get.Execute(other, e.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's expense = %v, want not found", err)
	}
}
