package tag_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetTag(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	mine := f.mustCreate(t, ctx, "mine", true)

	got, err := f.get.Execute(ctx, mine.ID)
	if err != nil || got != mine {
		t.Errorf("get = %+v, %v", got, err)
	}
	if _, err := f.get.Execute(other, mine.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's tag = %v, want not found", err)
	}
	if _, err := f.get.Execute(ctx, "not-an-id"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
}
