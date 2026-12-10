package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func TestCheckActiveUser(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	ctx := actor.WithUser(context.Background(), idOf(t, reg.User))
	check := user.CheckActiveUser{Users: f.users}

	if err := check.Execute(ctx); err != nil {
		t.Errorf("active user = %v, want nil", err)
	}
	if err := check.Execute(context.Background()); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("no actor = %v, want ErrUnauthorized", err)
	}
	if err := f.deleteMe.Execute(ctx); err != nil {
		t.Fatal(err)
	}
	if err := check.Execute(ctx); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("deleted user = %v, want ErrUnauthorized", err)
	}
}
