package valueobject

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// DateLayout is the text form of a calendar date ("2026-11-08"), used in the API.
const DateLayout = "2006-01-02"

// DateOf returns midnight UTC of t's calendar day. Every date in the domain (purchase
// dates, income dates, recurrence anchors) is normalized this way, so dates can be compared
// with == and stored in DATE columns.
func DateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ParseDate parses the "YYYY-MM-DD" form.
func ParseDate(s string) (time.Time, error) {
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, domainerr.Validation("invalid date %q: use YYYY-MM-DD", s)
	}
	return t, nil
}

// FormatDate formats a date as "YYYY-MM-DD".
func FormatDate(t time.Time) string { return t.Format(DateLayout) }

// DaysIn returns how many days the month has (28 to 31).
func DaysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// addMonthsClamped moves a date n months, keeping its day but clamping it to the last day
// of the target month: Jan 31 + 1 month is Feb 28 (or 29), never Mar 3.
func addMonthsClamped(date time.Time, n int) time.Time {
	ym := NewYearMonthFromDate(date).AddMonths(n)
	day := min(date.Day(), DaysIn(ym.Year, ym.Month))
	return time.Date(ym.Year, ym.Month, day, 0, 0, 0, 0, time.UTC)
}
