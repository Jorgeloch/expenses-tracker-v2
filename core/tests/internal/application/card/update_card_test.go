package card_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/card/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUpdateCard(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.account(t, ctx)
	c := f.mustCreate(t, ctx, a.ID.String(), "9420")
	f.mustCreate(t, ctx, a.ID.String(), "2265")

	got, err := f.update.Execute(ctx, dto.UpdateCardRequestDTO{ID: c.ID, Nickname: ts.Ptr("Virtual")})
	if err != nil || got.Nickname != "Virtual" || got.LastDigits != "9420" {
		t.Fatalf("update = %+v, %v", got, err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateCardRequestDTO{ID: c.ID, LastDigits: ts.Ptr("2265")}); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("digits of another card = %v, want conflict", err)
	}
}
