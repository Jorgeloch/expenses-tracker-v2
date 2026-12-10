package card_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteCardFreesItsDigits(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.account(t, ctx)
	c := f.mustCreate(t, ctx, a.ID.String(), "9420")

	if err := f.delete.Execute(ctx, c.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := f.delete.Execute(ctx, c.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleting twice = %v, want not found", err)
	}
	f.mustCreate(t, ctx, a.ID.String(), "9420")
}
