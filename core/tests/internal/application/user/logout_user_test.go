package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
)

func logoutWith(f fixture, token string) error {
	return f.logout.Execute(context.Background(), dto.LogoutUserRequestDTO{RefreshToken: token})
}

func TestLogoutUserRevokesTheWholeFamily(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	id := idOf(t, reg.User)
	other := f.mustRegister(t, "other@example.com")
	out, err := refreshWith(f, reg.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}

	if err := logoutWith(f, out.RefreshToken); err != nil {
		t.Fatal(err)
	}

	for _, tok := range f.tokens.OfUser(id) {
		if tok.RevokedAt == nil || !tok.RevokedAt.Equal(f.clock.now) {
			t.Errorf("token %v must be revoked now: %+v", tok.ID, tok.RevokedAt)
		}
	}
	if _, err := refreshWith(f, out.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("refresh after logout = %v, want ErrInvalidRefreshToken", err)
	}
	if _, err := refreshWith(f, other.RefreshToken); err != nil {
		t.Errorf("another user's session must be untouched: %v", err)
	}
}

func TestLogoutUserWithAnOlderTokenOfTheFamily(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")
	out, _ := refreshWith(f, reg.RefreshToken)

	if err := logoutWith(f, reg.RefreshToken); err != nil { // already used
		t.Fatal(err)
	}
	if _, err := refreshWith(f, out.RefreshToken); !errors.Is(err, user.ErrInvalidRefreshToken) {
		t.Errorf("the successor must be revoked too, got %v", err)
	}
}

func TestLogoutUserIsIdempotent(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")

	if err := logoutWith(f, "never-issued"); err != nil {
		t.Errorf("unknown token = %v, want nil (no oracle)", err)
	}
	if err := logoutWith(f, ""); err != nil {
		t.Errorf("empty token = %v, want nil", err)
	}
	for range 2 {
		if err := logoutWith(f, reg.RefreshToken); err != nil {
			t.Errorf("logout = %v, want nil also when already revoked", err)
		}
	}
}
