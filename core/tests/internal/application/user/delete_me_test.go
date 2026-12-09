package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func TestDeleteMe(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	ctx := actor.WithUser(context.Background(), idOf(t, reg.User))

	if err := f.deleteMe.Execute(ctx); err != nil {
		t.Fatalf("deleteMe: %v", err)
	}

	id := idOf(t, reg.User)
	stored := f.users.Users[id]
	if !stored.Deleted || stored.DeletedBy != id {
		t.Errorf("user should be soft-deleted by itself: %+v", stored)
	}
	if stored.User.Name != "" || stored.User.PasswordHash != "" || stored.User.Email == "jorge@example.com" {
		t.Errorf("personal data not anonymized: %+v", stored.User)
	}

	// The token is still valid, but the account is gone.
	if _, err := f.getMe.Execute(ctx); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("getMe after delete = %v, want ErrUnauthorized", err)
	}
	// The email is free again.
	f.mustRegister(t, "jorge@example.com")
}
