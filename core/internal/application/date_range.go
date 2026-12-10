package application

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxRangeYears caps date ranges that expand recurrences, so one request can't ask for
// centuries of weekly occurrences.
const MaxRangeYears = 10

// ParseDateRange parses a required "YYYY-MM-DD" range, both ends included.
func ParseDateRange(from, to string) (time.Time, time.Time, error) {
	if from == "" || to == "" {
		return time.Time{}, time.Time{}, domainerr.Validation("from and to must be provided (YYYY-MM-DD)")
	}
	f, err := valueobject.ParseDate(from)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	t, err := valueobject.ParseDate(to)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if t.Before(f) {
		return time.Time{}, time.Time{}, domainerr.Validation("to must not be before from")
	}
	if t.After(f.AddDate(MaxRangeYears, 0, 0)) {
		return time.Time{}, time.Time{}, domainerr.Validation("the range can't be longer than %d years", MaxRangeYears)
	}
	return f, t, nil
}

// ParseOptionalDate parses an optional "YYYY-MM-DD" value: "" gives nil.
func ParseOptionalDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	d, err := valueobject.ParseDate(s)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// ParseOptionalMoney parses an optional amount: nil gives nil.
func ParseOptionalMoney(s *string) (*valueobject.Money, error) {
	if s == nil {
		return nil, nil
	}
	m, err := valueobject.ParseMoney(*s)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
