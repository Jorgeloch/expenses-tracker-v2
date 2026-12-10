package entity

import (
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// RecurringExpense is an expense that repeats (rent, subscriptions). It is always
// recurring; series work like Income's: changing it from a date on splits the series.
//
// When charged to a card, BankAccountID is set (CardID optional), so its occurrences can be
// assigned to that account's bills and matched against invoices.
type RecurringExpense struct {
	ID            valueobject.ID
	UserID        valueobject.ID
	SeriesID      valueobject.ID
	Description   string
	Amount        valueobject.Money
	Recurrence    valueobject.Recurrence
	BankAccountID *valueobject.ID
	CardID        *valueobject.ID
}

// RecurringExpenseCharge says where a recurring expense is charged: nothing (cash), an
// account's bill, or a specific card of that account.
type RecurringExpenseCharge struct {
	Account *BankAccount
	Card    *Card
}

// NewRecurringExpense builds the first segment of a new series.
func NewRecurringExpense(userID valueobject.ID, description string, amount valueobject.Money, rule valueobject.Recurrence, charge RecurringExpenseCharge) (RecurringExpense, error) {
	e := RecurringExpense{UserID: userID, Description: description, Amount: amount, Recurrence: rule}
	if err := e.setCharge(charge); err != nil {
		return RecurringExpense{}, err
	}
	e.Description = strings.TrimSpace(e.Description)
	if err := e.validate(); err != nil {
		return RecurringExpense{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return RecurringExpense{}, err
	}
	e.ID, e.SeriesID = id, id
	return e, nil
}

// RecurringExpenseChanges are the editable fields; nil fields are kept.
type RecurringExpenseChanges struct {
	Description *string
	Amount      *valueobject.Money
	Recurrence  *valueobject.Recurrence
	// Charge, when set, replaces where the expense is charged (an empty charge means cash).
	Charge *RecurringExpenseCharge
}

// Change edits the expense in place, keeping it unchanged if any change is invalid.
func (e *RecurringExpense) Change(c RecurringExpenseChanges) error {
	changed := *e
	if err := changed.apply(c); err != nil {
		return err
	}
	*e = changed
	return nil
}

// SplitAt applies changes from date on; see Income.SplitAt.
func (e RecurringExpense) SplitAt(date time.Time, c RecurringExpenseChanges) (ended, next RecurringExpense, err error) {
	before, after, err := e.Recurrence.SplitAt(date)
	if err != nil {
		return RecurringExpense{}, RecurringExpense{}, err
	}
	if c.Recurrence != nil && c.Recurrence.Start.Before(valueobject.DateOf(date)) {
		return RecurringExpense{}, RecurringExpense{}, domainerr.Validation("the new recurrence can't start before %s", valueobject.FormatDate(date))
	}

	ended = e
	ended.Recurrence = before

	next = e
	next.Recurrence = after
	if err := next.apply(c); err != nil {
		return RecurringExpense{}, RecurringExpense{}, err
	}
	if next.ID, err = valueobject.GenerateID(); err != nil {
		return RecurringExpense{}, RecurringExpense{}, err
	}
	return ended, next, nil
}

// Stop ends the series on end (inclusive).
func (e *RecurringExpense) Stop(end time.Time) error {
	rule, err := e.Recurrence.StoppingOn(end)
	if err != nil {
		return err
	}
	e.Recurrence = rule
	return nil
}

func (e *RecurringExpense) apply(c RecurringExpenseChanges) error {
	if c.Description != nil {
		e.Description = strings.TrimSpace(*c.Description)
	}
	if c.Amount != nil {
		e.Amount = *c.Amount
	}
	if c.Recurrence != nil {
		e.Recurrence = *c.Recurrence
	}
	if c.Charge != nil {
		if err := e.setCharge(*c.Charge); err != nil {
			return err
		}
	}
	return e.validate()
}

func (e *RecurringExpense) setCharge(c RecurringExpenseCharge) error {
	e.BankAccountID, e.CardID = nil, nil
	if c.Account == nil {
		if c.Card != nil {
			return domainerr.Validation("a card needs its bank account")
		}
		return nil
	}
	accountID := c.Account.ID
	e.BankAccountID = &accountID
	if c.Card != nil {
		if c.Card.BankAccountID != accountID {
			return domainerr.Validation("card %s doesn't belong to the bank account", c.Card.LastDigits)
		}
		cardID := c.Card.ID
		e.CardID = &cardID
	}
	return nil
}

func (e RecurringExpense) validate() error {
	if e.UserID.IsZero() {
		return domainerr.Validation("recurring expense owner must be provided")
	}
	if err := validateDescription(e.Description); err != nil {
		return err
	}
	if !e.Amount.IsPositive() {
		return domainerr.Validation("amount must be greater than zero")
	}
	if e.Recurrence.Start.IsZero() {
		return domainerr.Validation("recurrence must be provided")
	}
	return nil
}
