package entity

import (
	"strings"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Income is money coming in: either standalone (IsRecurring false, on Date) or recurring
// (IsRecurring true, following Recurrence), e.g. a monthly salary or a weekly freelance
// payment.
//
// A recurring income is one segment of a series. Changing it "from date D on" ends this
// segment the day before D and starts a new one with the same SeriesID, so past
// occurrences keep their old values.
type Income struct {
	ID          valueobject.ID
	UserID      valueobject.ID
	SeriesID    valueobject.ID
	Description string
	Amount      valueobject.Money
	IsRecurring bool
	Date        time.Time
	Recurrence  *valueobject.Recurrence
}

// NewStandaloneIncome builds a one-off income.
func NewStandaloneIncome(userID valueobject.ID, description string, amount valueobject.Money, date time.Time) (Income, error) {
	if date.IsZero() {
		return Income{}, domainerr.Validation("date must be provided")
	}
	return newIncome(Income{UserID: userID, Description: description, Amount: amount, Date: valueobject.DateOf(date)})
}

// NewRecurringIncome builds the first segment of a new income series.
func NewRecurringIncome(userID valueobject.ID, description string, amount valueobject.Money, rule valueobject.Recurrence) (Income, error) {
	return newIncome(Income{UserID: userID, Description: description, Amount: amount, IsRecurring: true, Recurrence: &rule})
}

// IncomeChanges are the editable fields; nil fields are kept. Date applies to standalone
// incomes and Recurrence to recurring ones.
type IncomeChanges struct {
	Description *string
	Amount      *valueobject.Money
	Date        *time.Time
	Recurrence  *valueobject.Recurrence
}

// Change edits the income in place, keeping it unchanged if any change is invalid.
func (i *Income) Change(c IncomeChanges) error {
	changed := *i
	if err := changed.apply(c); err != nil {
		return err
	}
	*i = changed
	return nil
}

// SplitAt applies changes from date on: it returns this segment ending the day before
// date, and a new segment of the same series starting on the first occurrence on or after
// date (or on the start of changes.Recurrence, which can't be before date).
func (i Income) SplitAt(date time.Time, c IncomeChanges) (ended, next Income, err error) {
	if !i.IsRecurring {
		return Income{}, Income{}, domainerr.Validation("only a recurring income can be changed from a date on")
	}
	before, after, err := i.Recurrence.SplitAt(date)
	if err != nil {
		return Income{}, Income{}, err
	}
	if c.Recurrence != nil && c.Recurrence.Start.Before(valueobject.DateOf(date)) {
		return Income{}, Income{}, domainerr.Validation("the new recurrence can't start before %s", valueobject.FormatDate(date))
	}

	ended = i
	ended.Recurrence = &before

	next = i
	next.Recurrence = &after
	if err := next.apply(c); err != nil {
		return Income{}, Income{}, err
	}
	if next.ID, err = valueobject.GenerateID(); err != nil {
		return Income{}, Income{}, err
	}
	return ended, next, nil
}

// Stop ends a recurring income on end (inclusive).
func (i *Income) Stop(end time.Time) error {
	if !i.IsRecurring {
		return domainerr.Validation("only a recurring income can be stopped")
	}
	rule, err := i.Recurrence.StoppingOn(end)
	if err != nil {
		return err
	}
	i.Recurrence = &rule
	return nil
}

func (i *Income) apply(c IncomeChanges) error {
	if c.Description != nil {
		i.Description = *c.Description
	}
	if c.Amount != nil {
		i.Amount = *c.Amount
	}
	if c.Date != nil {
		if i.IsRecurring {
			return domainerr.Validation("a recurring income has a recurrence, not a date")
		}
		i.Date = valueobject.DateOf(*c.Date)
	}
	if c.Recurrence != nil {
		if !i.IsRecurring {
			return domainerr.Validation("a standalone income has a date, not a recurrence")
		}
		rule := *c.Recurrence
		i.Recurrence = &rule
	}
	i.Description = strings.TrimSpace(i.Description)
	return i.validate()
}

func newIncome(i Income) (Income, error) {
	i.Description = strings.TrimSpace(i.Description)
	if err := i.validate(); err != nil {
		return Income{}, err
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return Income{}, err
	}
	i.ID, i.SeriesID = id, id
	return i, nil
}

func (i Income) validate() error {
	if i.UserID.IsZero() {
		return domainerr.Validation("income owner must be provided")
	}
	if err := validateDescription(i.Description); err != nil {
		return err
	}
	if !i.Amount.IsPositive() {
		return domainerr.Validation("amount must be greater than zero")
	}
	if i.IsRecurring != (i.Recurrence != nil) {
		return domainerr.Validation("a recurring income needs a recurrence, and only it")
	}
	return nil
}
