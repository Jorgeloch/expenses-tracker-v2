package user_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

func TestRegisterUser(t *testing.T) {
	f := newFixture()
	out := f.mustRegister(t, "Jorge@Example.com")

	if out.Token != "token-"+out.User.ID {
		t.Errorf("unexpected token %q", out.Token)
	}
	if out.User.Email != "jorge@example.com" || out.User.Name != "Jorge" {
		t.Errorf("unexpected user %+v", out.User)
	}
	id := idOf(t, out.User)
	stored := f.users.Users[id]
	if stored.User.PasswordHash != "hashed:s3cret-pass" {
		t.Errorf("password should be stored hashed, got %q", stored.User.PasswordHash)
	}
	if stored.CreatedBy != id {
		t.Errorf("created_by should be the new user itself, got %v", stored.CreatedBy)
	}
}

func TestRegisterUserErrors(t *testing.T) {
	f := newFixture()
	f.mustRegister(t, "jorge@example.com")

	tests := map[string]struct {
		in   dto.RegisterUserRequestDTO
		want error
	}{
		"duplicate email (case-insensitive)": {dto.RegisterUserRequestDTO{Name: "J", Email: "JORGE@example.com", Password: "s3cret-pass"}, domainerr.ErrConflict},
		"short password":                     {dto.RegisterUserRequestDTO{Name: "J", Email: "a@b.com", Password: "short"}, domainerr.ErrValidation},
		"password too long":                  {dto.RegisterUserRequestDTO{Name: "J", Email: "a@b.com", Password: strings.Repeat("a", user.MaxPasswordLength+1)}, domainerr.ErrValidation},
		"invalid email":                      {dto.RegisterUserRequestDTO{Name: "J", Email: "nope", Password: "s3cret-pass"}, domainerr.ErrValidation},
		"missing name":                       {dto.RegisterUserRequestDTO{Email: "a@b.com", Password: "s3cret-pass"}, domainerr.ErrValidation},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := f.register.Execute(context.Background(), tt.in); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRegisterUserIssuesARefreshToken(t *testing.T) {
	f := newFixture()
	out := f.mustRegister(t, "jorge@example.com")

	if out.RefreshToken == "" || !out.ExpiresAt.Equal(f.clock.now.Add(accessTTL)) || !out.RefreshExpiresAt.Equal(f.clock.now.Add(idleTTL)) {
		t.Errorf("response = %+v", out)
	}
	stored := f.tokens.OfUser(idOf(t, out.User))
	if len(stored) != 1 || stored[0].TokenHash != "hash:"+out.RefreshToken || stored[0].TokenHash == out.RefreshToken {
		t.Errorf("stored tokens = %+v; the row must keep the hash, never the plain token", stored)
	}
	if f.tokens.CreatedBy(stored[0].ID) != idOf(t, out.User) {
		t.Error("created_by must be the new user")
	}
}
