package user

import (
	"unicode/utf8"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

const (
	// MinPasswordLength is the shortest password accepted on registration.
	MinPasswordLength = 8
	// MaxPasswordLength caps password size. Argon2 has no input limit, but an upper bound
	// keeps request bodies and hashing work predictable.
	MaxPasswordLength = 256
)

// validatePassword checks the password length, counted in characters.
func validatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < MinPasswordLength {
		return domainerr.Validation("password must have at least %d characters", MinPasswordLength)
	}
	if n > MaxPasswordLength {
		return domainerr.Validation("password must have at most %d characters", MaxPasswordLength)
	}
	return nil
}
