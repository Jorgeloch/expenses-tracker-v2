package entity

import (
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Card is a credit card of a BankAccount, identified on invoices by its last 4 digits.
// The last digits are unique among the live cards of an account.
type Card struct {
	ID            valueobject.ID
	UserID        valueobject.ID
	BankAccountID valueobject.ID
	LastDigits    string
	Nickname      string
}

// NewCard validates and builds a card of the account with a fresh ID.
func NewCard(account BankAccount, lastDigits, nickname string) (Card, error) {
	c := Card{
		UserID:        account.UserID,
		BankAccountID: account.ID,
		LastDigits:    strings.TrimSpace(lastDigits),
		Nickname:      strings.TrimSpace(nickname),
	}
	if c.BankAccountID.IsZero() {
		return Card{}, domainerr.Validation("card's bank account must be provided")
	}
	if err := c.validate(); err != nil {
		return Card{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return Card{}, err
	}
	c.ID = id
	return c, nil
}

// CardChanges are the editable fields; nil fields are kept.
type CardChanges struct {
	LastDigits *string
	Nickname   *string
}

// Change applies the changes, keeping the card unchanged if any of them is invalid.
func (c *Card) Change(ch CardChanges) error {
	changed := *c
	if ch.LastDigits != nil {
		changed.LastDigits = strings.TrimSpace(*ch.LastDigits)
	}
	if ch.Nickname != nil {
		changed.Nickname = strings.TrimSpace(*ch.Nickname)
	}
	if err := changed.validate(); err != nil {
		return err
	}
	*c = changed
	return nil
}

func (c Card) validate() error {
	if len(c.LastDigits) != 4 || strings.Trim(c.LastDigits, "0123456789") != "" {
		return domainerr.Validation("last digits must be exactly 4 digits")
	}
	if len([]rune(c.Nickname)) > MaxNicknameLength {
		return domainerr.Validation("nickname must have at most %d characters", MaxNicknameLength)
	}
	return nil
}
