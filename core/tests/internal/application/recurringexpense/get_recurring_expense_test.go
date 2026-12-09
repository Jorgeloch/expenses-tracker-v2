package recurringexpense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetRecurringExpense(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	if got, err := f.get.Execute(ctx, r.ID); err != nil || got.ID != r.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	other, _ := ts.UserContext(t)
	if _, err := f.get.Execute(other, r.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's expense = %v, want not found", err)
	}
}
