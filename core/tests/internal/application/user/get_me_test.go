package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func TestGetMe(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")

	got, err := f.getMe.Execute(actor.WithUser(context.Background(), idOf(t, reg.User)))
	if err != nil || got.ID != reg.User.ID {
		t.Fatalf("getMe = %+v, %v", got, err)
	}
	if _, err := f.getMe.Execute(context.Background()); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("without an actor want ErrUnauthorized, got %v", err)
	}
}
