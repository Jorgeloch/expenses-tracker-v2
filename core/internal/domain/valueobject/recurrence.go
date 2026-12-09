package valueobject

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// MaxRecurrenceInterval caps "every N units"; larger values are almost certainly typos.
const MaxRecurrenceInterval = 100

// Recurrence is a repetition rule: every Interval weeks, months or years, from Start until
// End (inclusive, optional).
//
// Only the rule is stored, never the occurrences. The n-th occurrence is always computed
// from the anchor (Start + n·Interval units), never from the previous occurrence, so a
// monthly rule anchored on the 31st gives Jan 31, Feb 28, Mar 31… without drifting.
//   - WEEKLY keeps Start's weekday.
//   - MONTHLY keeps Start's day of month, clamped to shorter months.
//   - YEARLY keeps Start's day and month (Feb 29 becomes Feb 28 in common years).
type Recurrence struct {
	Frequency Frequency
	Interval  int
	Start     time.Time
	End       *time.Time
}

// NewRecurrence validates and builds a rule. Start and End are normalized to dates.
func NewRecurrence(frequency Frequency, interval int, start time.Time, end *time.Time) (Recurrence, error) {
	if _, err := ParseFrequency(string(frequency)); err != nil {
		return Recurrence{}, err
	}
	if interval < 1 || interval > MaxRecurrenceInterval {
		return Recurrence{}, domainerr.Validation("interval must be between 1 and %d", MaxRecurrenceInterval)
	}
	if start.IsZero() {
		return Recurrence{}, domainerr.Validation("recurrence start must be provided")
	}
	r := Recurrence{Frequency: frequency, Interval: interval, Start: DateOf(start)}
	if end != nil {
		return r.EndingOn(*end)
	}
	return r, nil
}

// EndingOn returns a copy of the rule that stops on end (inclusive).
func (r Recurrence) EndingOn(end time.Time) (Recurrence, error) {
	end = DateOf(end)
	if end.Before(r.Start) {
		return Recurrence{}, domainerr.Validation("recurrence end %s is before its start %s", FormatDate(end), FormatDate(r.Start))
	}
	r.End = &end
	return r, nil
}

// StoppingOn ends the rule on end (inclusive). Unlike EndingOn it never extends the rule:
// stopping an already ended segment of a series later would overlap the next segment.
func (r Recurrence) StoppingOn(end time.Time) (Recurrence, error) {
	if r.End != nil && DateOf(end).After(*r.End) {
		return Recurrence{}, domainerr.Validation("this segment already ends on %s", FormatDate(*r.End))
	}
	return r.EndingOn(end)
}

// Occurrences returns the dates of the rule between from and to, both included.
func (r Recurrence) Occurrences(from, to time.Time) []time.Time {
	from, to = DateOf(from), DateOf(to)
	if r.End != nil && r.End.Before(to) {
		to = *r.End
	}
	var dates []time.Time
	for n := r.firstIndexNear(from); ; n++ {
		d := r.nth(n)
		if d.After(to) {
			return dates
		}
		if !d.Before(from) {
			dates = append(dates, d)
		}
	}
}

// Includes reports whether date is an occurrence of the rule.
func (r Recurrence) Includes(date time.Time) bool {
	return len(r.Occurrences(date, date)) == 1
}

// NextOnOrAfter returns the first occurrence on or after date, and false when the rule
// ends before that.
func (r Recurrence) NextOnOrAfter(date time.Time) (time.Time, bool) {
	date = DateOf(date)
	for n := r.firstIndexNear(date); ; n++ {
		d := r.nth(n)
		if r.End != nil && d.After(*r.End) {
			return time.Time{}, false
		}
		if !d.Before(date) {
			return d, true
		}
	}
}

// SplitAt cuts the rule at date for "change from this date on" edits:
//   - before is the same rule ending the day before date;
//   - after keeps the cadence and End, anchored on the first occurrence on or after date.
//
// It fails when there is no occurrence before date (change the rule in place instead) or
// none from date on.
func (r Recurrence) SplitAt(date time.Time) (before, after Recurrence, err error) {
	date = DateOf(date)
	if !r.Start.Before(date) {
		return Recurrence{}, Recurrence{}, domainerr.Validation("the series starts on %s; to change it from %s, edit it without a split date", FormatDate(r.Start), FormatDate(date))
	}
	next, ok := r.NextOnOrAfter(date)
	if !ok {
		return Recurrence{}, Recurrence{}, domainerr.Validation("the series has no occurrences on or after %s", FormatDate(date))
	}
	before, err = r.EndingOn(date.AddDate(0, 0, -1))
	if err != nil {
		return Recurrence{}, Recurrence{}, err
	}
	after = r
	after.Start = next
	return before, after, nil
}

// nth returns the n-th occurrence (n ≥ 0), counted from Start.
func (r Recurrence) nth(n int) time.Time {
	switch r.Frequency {
	case Weekly:
		return r.Start.AddDate(0, 0, 7*n*r.Interval)
	case Yearly:
		return addMonthsClamped(r.Start, 12*n*r.Interval)
	default:
		return addMonthsClamped(r.Start, n*r.Interval)
	}
}

// firstIndexNear returns an index whose occurrence is on or before date (or 0), so loops
// over a far-away range don't have to start from the anchor.
func (r Recurrence) firstIndexNear(date time.Time) int {
	if !date.After(r.Start) {
		return 0
	}
	var units int
	switch r.Frequency {
	case Weekly:
		units = int(date.Sub(r.Start).Hours()/24) / 7
	case Yearly:
		units = date.Year() - r.Start.Year()
	default:
		units = (date.Year()-r.Start.Year())*12 + int(date.Month()-r.Start.Month())
	}
	return max(0, units/r.Interval-1)
}
