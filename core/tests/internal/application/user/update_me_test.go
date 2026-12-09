package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func TestUpdateMe(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	ctx := actor.WithUser(context.Background(), idOf(t, reg.User))

	name := "Jorge Loch"
	u, err := f.updateMe.Execute(ctx, dto.UpdateMeRequestDTO{Name: &name})
	if err != nil || u.Name != name {
		t.Fatalf("updateMe = %+v, %v", u, err)
	}
	if got, _ := f.getMe.Execute(ctx); got.Name != name {
		t.Errorf("change not persisted: %q", got.Name)
	}

	// Nil fields are kept.
	if u, err := f.updateMe.Execute(ctx, dto.UpdateMeRequestDTO{}); err != nil || u.Name != name {
		t.Errorf("empty update = %+v, %v", u, err)
	}
}

func TestUpdateMeErrors(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	ctx := actor.WithUser(context.Background(), idOf(t, reg.User))

	empty := " "
	if _, err := f.updateMe.Execute(ctx, dto.UpdateMeRequestDTO{Name: &empty}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("empty name = %v, want ErrValidation", err)
	}
	if _, err := f.updateMe.Execute(context.Background(), dto.UpdateMeRequestDTO{}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("without an actor want ErrUnauthorized, got %v", err)
	}
}
