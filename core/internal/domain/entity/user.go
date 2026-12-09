package entity

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// User owns every other piece of data (bank accounts, expenses, incomes, tags).
type User struct {
	ID           valueobject.ID
	Name         string
	Email        string
	PasswordHash string
}

// NewUser validates and builds a new user with a fresh ID.
// The email is trimmed and lowercased so lookups and the unique index are case-insensitive.
func NewUser(name, email, passwordHash string) (User, error) {
	user := User{
		Name:         strings.TrimSpace(name),
		Email:        NormalizeEmail(email),
		PasswordHash: passwordHash,
	}
	if err := user.validate(); err != nil {
		return User{}, err
	}

	id, err := valueobject.GenerateID()
	if err != nil {
		return User{}, err
	}
	user.ID = id
	return user, nil
}

// Rename changes the user's name, keeping the user unchanged if the new name is invalid.
func (u *User) Rename(name string) error {
	renamed := *u
	renamed.Name = strings.TrimSpace(name)
	if err := renamed.validate(); err != nil {
		return err
	}
	*u = renamed
	return nil
}

// Anonymize removes the personal data, as required by the LGPD right to erasure.
// The rest of the account's data is erased separately (repository.IAccountDataRepository);
// what is left of it carries only the user's ID, until the operator's purge removes it.
func (u *User) Anonymize() {
	u.Name = ""
	u.Email = fmt.Sprintf("deleted-%s@anon.invalid", u.ID)
	u.PasswordHash = ""
}

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (u User) validate() error {
	if u.Name == "" {
		return domainerr.Validation("name must be provided")
	}
	addr, err := mail.ParseAddress(u.Email)
	if err != nil || addr.Address != u.Email {
		return domainerr.Validation("invalid email %q", u.Email)
	}
	if u.PasswordHash == "" {
		return domainerr.Validation("password hash must be provided")
	}
	return nil
}
