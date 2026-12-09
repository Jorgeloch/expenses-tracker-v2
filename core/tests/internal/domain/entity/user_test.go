package entity_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func TestNewUser(t *testing.T) {
	u, err := entity.NewUser("  Jorge ", " Jorge@Example.COM ", "hash")
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	if u.ID.IsZero() || u.Name != "Jorge" || u.Email != "jorge@example.com" {
		t.Errorf("unexpected user: %+v", u)
	}
}

func TestNewUserValidation(t *testing.T) {
	tests := map[string]struct{ name, email, hash string }{
		"empty name":    {"", "a@b.com", "hash"},
		"invalid email": {"A", "not-an-email", "hash"},
		"display name":  {"A", "A <a@b.com>", "hash"},
		"no hash":       {"A", "a@b.com", ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := entity.NewUser(tt.name, tt.email, tt.hash); !errors.Is(err, domainerr.ErrValidation) {
				t.Errorf("want validation error, got %v", err)
			}
		})
	}
}

func TestRename(t *testing.T) {
	u, _ := entity.NewUser("Jorge", "jorge@example.com", "hash")
	if err := u.Rename(" Jorge Loch "); err != nil || u.Name != "Jorge Loch" {
		t.Fatalf("Rename = %v, name %q", err, u.Name)
	}
	if err := u.Rename(" "); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("empty name should fail, got %v", err)
	}
	if u.Name != "Jorge Loch" {
		t.Errorf("a failed rename must not change the user, name = %q", u.Name)
	}
}

func TestAnonymize(t *testing.T) {
	u, _ := entity.NewUser("Jorge", "jorge@example.com", "hash")
	u.Anonymize()
	if u.Name != "" || u.PasswordHash != "" {
		t.Errorf("personal data left after Anonymize: %+v", u)
	}
	if !strings.HasPrefix(u.Email, "deleted-"+u.ID.String()) || strings.Contains(u.Email, "jorge") {
		t.Errorf("email not anonymized: %q", u.Email)
	}
}
