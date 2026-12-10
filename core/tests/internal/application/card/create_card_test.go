package card_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateCard(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.account(t, ctx)

	c := f.mustCreate(t, ctx, a.ID.String(), "9420")
	if c.BankAccountID != a.ID.String() || c.LastDigits != "9420" {
		t.Errorf("unexpected card %+v", c)
	}
	if _, err := f.create.Execute(ctx, dto.CreateCardRequestDTO{BankAccountID: a.ID.String(), LastDigits: "9420"}); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate digits = %v, want conflict", err)
	}
	// The same digits on another account are fine.
	f.mustCreate(t, ctx, f.account(t, ctx).ID.String(), "9420")
}

func TestCreateCardOnAnotherUsersAccount(t *testing.T) {
	f := newFixture()
	owner, _ := ts.UserContext(t)
	intruder, _ := ts.UserContext(t)
	a := f.account(t, owner)
	if _, err := f.create.Execute(intruder, dto.CreateCardRequestDTO{BankAccountID: a.ID.String(), LastDigits: "1234"}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's account = %v, want not found", err)
	}
}
