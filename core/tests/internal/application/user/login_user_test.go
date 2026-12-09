package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
)

func TestLoginUser(t *testing.T) {
	f := newFixture()
	reg := f.mustRegister(t, "jorge@example.com")

	out, err := f.login.Execute(context.Background(), dto.LoginUserRequestDTO{Email: " JORGE@example.com", Password: "s3cret-pass"})
	if err != nil || out.User.ID != reg.User.ID || out.Token == "" {
		t.Fatalf("login = %+v, %v", out, err)
	}
}

func TestLoginUserInvalidCredentials(t *testing.T) {
	f := newFixture()
	f.mustRegister(t, "jorge@example.com")

	for _, in := range []dto.LoginUserRequestDTO{
		{Email: "jorge@example.com", Password: "wrong-pass"},
		{Email: "nobody@example.com", Password: "s3cret-pass"},
	} {
		if _, err := f.login.Execute(context.Background(), in); !errors.Is(err, user.ErrInvalidCredentials) {
			t.Errorf("login(%s) = %v, want ErrInvalidCredentials", in.Email, err)
		}
	}
}
