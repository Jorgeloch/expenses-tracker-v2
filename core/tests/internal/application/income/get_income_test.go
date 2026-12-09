package income_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetIncome(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)
	if got, err := f.get.Execute(ctx, s.ID); err != nil || got.ID != s.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	other, _ := ts.UserContext(t)
	if _, err := f.get.Execute(other, s.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's income = %v, want not found", err)
	}
}
