package bankaccount_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetBankAccount(t *testing.T) {
	f := newFixture()
	mine, _ := ts.UserContext(t)
	theirs, _ := ts.UserContext(t)
	a := f.mustCreate(t, mine)

	if got, err := f.get.Execute(mine, a.ID); err != nil || got.ID != a.ID {
		t.Errorf("get = %+v, %v", got, err)
	}
	for name, id := range map[string]string{"another user's": a.ID, "malformed": "nope"} {
		ctx := theirs
		if name == "malformed" {
			ctx = mine
		}
		if _, err := f.get.Execute(ctx, id); !errors.Is(err, domainerr.ErrNotFound) {
			t.Errorf("%s ID = %v, want not found", name, err)
		}
	}
}
