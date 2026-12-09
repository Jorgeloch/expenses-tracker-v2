package entity_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func TestNewCard(t *testing.T) {
	a := newAccount(t, 1, 9)
	c := newCard(t, a, " 9420 ")
	if c.LastDigits != "9420" || c.BankAccountID != a.ID || c.UserID != a.UserID {
		t.Errorf("unexpected card %+v", c)
	}
	for _, digits := range []string{"942", "94201", "94a0", ""} {
		if _, err := entity.NewCard(a, digits, ""); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("NewCard(%q) should be a validation error, got %v", digits, err)
		}
	}
}

func TestCardChange(t *testing.T) {
	c := newCard(t, newAccount(t, 1, 9), "9420")
	digits, bad := "2265", "x"
	if err := c.Change(entity.CardChanges{LastDigits: &digits}); err != nil || c.LastDigits != "2265" {
		t.Fatalf("Change = %v, digits %q", err, c.LastDigits)
	}
	if err := c.Change(entity.CardChanges{LastDigits: &bad}); !errors.Is(err, domainerr.ErrValidation) || c.LastDigits != "2265" {
		t.Errorf("invalid change = %v, digits %q", err, c.LastDigits)
	}
}
