package entity

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// OverrideParentKind says which kind of series an override belongs to.
type OverrideParentKind string

const (
	OverrideOfIncome           OverrideParentKind = "INCOME"
	OverrideOfRecurringExpense OverrideParentKind = "RECURRING_EXPENSE"
)

// OccurrenceOverride changes a single occurrence of a recurring income or expense without
// touching the rule: either a different Amount (a bonus month) or Skipped (a client didn't
// pay this week). There is at most one live override per (parent, date).
type OccurrenceOverride struct {
	ID         valueobject.ID
	ParentKind OverrideParentKind
	ParentID   valueobject.ID
	Date       time.Time
	Amount     *valueobject.Money
	Skipped    bool
}

// NewOccurrenceOverride validates an override of the occurrence on date of rule. Exactly
// one of amount (positive) or skipped must be given.
func NewOccurrenceOverride(kind OverrideParentKind, parentID valueobject.ID, rule valueobject.Recurrence, date time.Time, amount *valueobject.Money, skipped bool) (OccurrenceOverride, error) {
	date = valueobject.DateOf(date)
	if !rule.Includes(date) {
		return OccurrenceOverride{}, domainerr.Validation("%s is not an occurrence of this series", valueobject.FormatDate(date))
	}
	if (amount != nil) == skipped {
		return OccurrenceOverride{}, domainerr.Validation("give either a new amount or skipped=true")
	}
	if amount != nil && !amount.IsPositive() {
		return OccurrenceOverride{}, domainerr.Validation("amount must be greater than zero")
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return OccurrenceOverride{}, err
	}
	return OccurrenceOverride{ID: id, ParentKind: kind, ParentID: parentID, Date: date, Amount: amount, Skipped: skipped}, nil
}
