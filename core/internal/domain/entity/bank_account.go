package entity

import (
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxNicknameLength caps the optional nicknames of bank accounts and cards.
const MaxNicknameLength = 60

// BankAccount is a user's credit account at a bank. One bill covers every card of the
// account, so the closing and due days live here. A user may have several accounts at the
// same bank (e.g. personal and business).
type BankAccount struct {
	ID         valueobject.ID
	UserID     valueobject.ID
	BankCode   string
	Nickname   string
	ClosingDay int
	DueDay     int
}

// NewBankAccount validates and builds an account with a fresh ID.
func NewBankAccount(userID valueobject.ID, bankCode, nickname string, closingDay, dueDay int) (BankAccount, error) {
	a := BankAccount{
		UserID:     userID,
		BankCode:   strings.TrimSpace(bankCode),
		Nickname:   strings.TrimSpace(nickname),
		ClosingDay: closingDay,
		DueDay:     dueDay,
	}
	if a.UserID.IsZero() {
		return BankAccount{}, domainerr.Validation("bank account owner must be provided")
	}
	if a.BankCode == "" {
		return BankAccount{}, domainerr.Validation("bank must be provided")
	}
	if err := a.validate(); err != nil {
		return BankAccount{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return BankAccount{}, err
	}
	a.ID = id
	return a, nil
}

// BankAccountChanges are the editable fields; nil fields are kept.
type BankAccountChanges struct {
	Nickname   *string
	ClosingDay *int
	DueDay     *int
}

// Change applies the changes, keeping the account unchanged if any of them is invalid.
func (a *BankAccount) Change(c BankAccountChanges) error {
	changed := *a
	if c.Nickname != nil {
		changed.Nickname = strings.TrimSpace(*c.Nickname)
	}
	if c.ClosingDay != nil {
		changed.ClosingDay = *c.ClosingDay
	}
	if c.DueDay != nil {
		changed.DueDay = *c.DueDay
	}
	if err := changed.validate(); err != nil {
		return err
	}
	*a = changed
	return nil
}

// InvoiceCompetence returns the month of the bill a purchase made on that date belongs to.
//
// The bill closes on ClosingDay (clamped to short months); a purchase on or after the
// closing day goes to the next bill. The competence is the month the bill is due: the
// closing month when DueDay is after ClosingDay, otherwise the month after it.
//
// Example with closing day 1 and due day 9: a purchase on Oct 5 is in the bill that closes
// on Nov 1 and is due on Nov 9, so its competence is 2026-11.
func (a BankAccount) InvoiceCompetence(purchase time.Time) valueobject.YearMonth {
	month := valueobject.NewYearMonthFromDate(purchase)
	closing := min(a.ClosingDay, valueobject.DaysIn(month.Year, month.Month))
	if purchase.Day() >= closing {
		month = month.AddMonths(1)
	}
	if a.DueDay <= a.ClosingDay {
		month = month.AddMonths(1)
	}
	return month
}

func (a BankAccount) validate() error {
	if a.ClosingDay < 1 || a.ClosingDay > 31 {
		return domainerr.Validation("closing day must be between 1 and 31")
	}
	if a.DueDay < 1 || a.DueDay > 31 {
		return domainerr.Validation("due day must be between 1 and 31")
	}
	if len([]rune(a.Nickname)) > MaxNicknameLength {
		return domainerr.Validation("nickname must have at most %d characters", MaxNicknameLength)
	}
	return nil
}
