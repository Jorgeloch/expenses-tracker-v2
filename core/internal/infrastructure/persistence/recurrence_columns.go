package persistence

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// recurrenceColumns are the rule columns shared by incomes and recurring_expenses. They
// are nullable because standalone incomes have no rule.
type recurrenceColumns struct {
	Frequency     *string
	IntervalCount *int
	StartDate     *time.Time `gorm:"type:date"`
	EndDate       *time.Time `gorm:"type:date"`
}

func newRecurrenceColumns(r *valueobject.Recurrence) recurrenceColumns {
	if r == nil {
		return recurrenceColumns{}
	}
	frequency, interval, start := string(r.Frequency), r.Interval, r.Start
	return recurrenceColumns{Frequency: &frequency, IntervalCount: &interval, StartDate: &start, EndDate: r.End}
}

// toRecurrence rebuilds the rule; nil when the row has none.
func (c recurrenceColumns) toRecurrence() *valueobject.Recurrence {
	if c.Frequency == nil || c.IntervalCount == nil || c.StartDate == nil {
		return nil
	}
	r := valueobject.Recurrence{
		Frequency: valueobject.Frequency(*c.Frequency),
		Interval:  *c.IntervalCount,
		Start:     valueobject.DateOf(*c.StartDate),
	}
	if c.EndDate != nil {
		end := valueobject.DateOf(*c.EndDate)
		r.End = &end
	}
	return &r
}

func (c recurrenceColumns) updates() map[string]any {
	return map[string]any{
		"frequency":      c.Frequency,
		"interval_count": c.IntervalCount,
		"start_date":     c.StartDate,
		"end_date":       c.EndDate,
	}
}

// activeInRange is the condition for rule rows active at some point in [from, to].
const activeInRange = "start_date <= ? AND (end_date IS NULL OR end_date >= ?)"
