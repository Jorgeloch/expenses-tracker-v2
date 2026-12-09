package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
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

func TestDeleteMeErasesTheAccountDataBeforeTheUser(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)
	data := &testsupport.InMemoryAccountData{Users: f.users}
	uc := user.DeleteMe{Users: f.users, AccountData: data, Tx: testsupport.NoTx{}}

	if err := uc.Execute(actor.WithUser(context.Background(), id)); err != nil {
		t.Fatalf("deleteMe: %v", err)
	}
	if len(data.Erased) != 1 || data.Erased[0] != id {
		t.Fatalf("Erase calls = %v, want one for the user", data.Erased)
	}
	if len(data.LiveWhenErased) != 1 || !data.LiveWhenErased[0] {
		t.Error("the data must be erased before the user is soft-deleted")
	}
	if !f.users.Users[id].Deleted {
		t.Error("the user should be soft-deleted")
	}
}

func TestDeleteMeEraseErrorLeavesTheUserAlone(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)
	boom := errors.New("boom")
	uc := user.DeleteMe{Users: f.users, AccountData: &testsupport.InMemoryAccountData{EraseErr: boom}, Tx: testsupport.NoTx{}}

	if err := uc.Execute(actor.WithUser(context.Background(), id)); !errors.Is(err, boom) {
		t.Fatalf("deleteMe = %v, want the Erase error", err)
	}
	stored := f.users.Users[id]
	if stored.Deleted || stored.User.Name == "" || stored.User.PasswordHash == "" {
		t.Errorf("the user was changed although the erasure failed: %+v", stored)
	}
}

func TestDeleteMeUnknownOrDeletedUser(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)
	data := &testsupport.InMemoryAccountData{}
	uc := user.DeleteMe{Users: f.users, AccountData: data, Tx: testsupport.NoTx{}}
	ctx := actor.WithUser(context.Background(), id)

	if err := uc.Execute(ctx); err != nil {
		t.Fatal(err)
	}
	if err := uc.Execute(ctx); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("second deleteMe = %v, want ErrUnauthorized", err)
	}
	stranger, _ := valueobject.GenerateID()
	if err := uc.Execute(actor.WithUser(context.Background(), stranger)); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("unknown user = %v, want ErrUnauthorized", err)
	}
	if len(data.Erased) != 1 {
		t.Errorf("Erase calls = %d, want 1 (only the first deletion)", len(data.Erased))
	}
}
