package valueobject

import (
	"fmt"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// YearMonth is a calendar month, used as the "competence" an amount belongs to
// (e.g. the month a credit-card bill is due).
type YearMonth struct {
	Year  int
	Month time.Month
}

const yearMonthLayout = "2006-01"

// NewYearMonth validates and builds a YearMonth.
func NewYearMonth(year int, month time.Month) (YearMonth, error) {
	if month < time.January || month > time.December {
		return YearMonth{}, domainerr.Validation("invalid month: %d", month)
	}
	if year < 1 || year > 9999 {
		return YearMonth{}, domainerr.Validation("invalid year: %d", year)
	}
	return YearMonth{Year: year, Month: month}, nil
}

// NewYearMonthFromDate returns the month that contains the date.
func NewYearMonthFromDate(date time.Time) YearMonth {
	return YearMonth{Year: date.Year(), Month: date.Month()}
}

// ParseYearMonth parses the "YYYY-MM" form, e.g. "2026-11".
func ParseYearMonth(s string) (YearMonth, error) {
	t, err := time.Parse(yearMonthLayout, s)
	if err != nil {
		return YearMonth{}, domainerr.Validation("invalid month %q: use YYYY-MM", s)
	}
	return NewYearMonthFromDate(t), nil
}

// String formats the month as "YYYY-MM".
func (ym YearMonth) String() string {
	return fmt.Sprintf("%04d-%02d", ym.Year, int(ym.Month))
}

// IsZero reports whether the YearMonth wasn't set.
func (ym YearMonth) IsZero() bool { return ym == YearMonth{} }

// FirstDay returns midnight UTC of the first day of the month. The database stores
// competences this way, in a DATE column.
func (ym YearMonth) FirstDay() time.Time {
	return time.Date(ym.Year, ym.Month, 1, 0, 0, 0, 0, time.UTC)
}

// AddMonths moves n months forward (or backward when n is negative).
func (ym YearMonth) AddMonths(n int) YearMonth {
	total := ym.Year*12 + int(ym.Month-1) + n
	return YearMonth{Year: total / 12, Month: time.Month(total%12 + 1)}
}

// Compare returns -1, 0 or +1 when ym is before, equal to or after other.
func (ym YearMonth) Compare(other YearMonth) int {
	a, b := ym.Year*12+int(ym.Month), other.Year*12+int(other.Month)
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// Before reports whether ym is earlier than other.
func (ym YearMonth) Before(other YearMonth) bool { return ym.Compare(other) < 0 }

// After reports whether ym is later than other.
func (ym YearMonth) After(other YearMonth) bool { return ym.Compare(other) > 0 }

// YearMonthRange lists every month from `from` to `to`, both included.
// It returns an empty slice when `to` is before `from`.
func YearMonthRange(from, to YearMonth) []YearMonth {
	months := []YearMonth{}
	for m := from; !m.After(to); m = m.AddMonths(1) {
		months = append(months, m)
	}
	return months
}
