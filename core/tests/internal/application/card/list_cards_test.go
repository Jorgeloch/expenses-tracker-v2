package card_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListCards(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, other := f.account(t, ctx), f.account(t, ctx)
	f.mustCreate(t, ctx, a.ID.String(), "9420")
	f.mustCreate(t, ctx, a.ID.String(), "2265")
	f.mustCreate(t, ctx, other.ID.String(), "1111")

	if cards, err := ts.Items(f.list.Execute(ctx, dto.ListCardsRequestDTO{BankAccountID: a.ID.String()})); err != nil || len(cards) != 2 {
		t.Errorf("list = %+v, %v", cards, err)
	}
	stranger, _ := ts.UserContext(t)
	if _, err := ts.Items(f.list.Execute(stranger, dto.ListCardsRequestDTO{BankAccountID: a.ID.String()})); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's account = %v, want not found", err)
	}
}
