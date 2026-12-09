package valueobject_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func mustRule(t *testing.T, f valueobject.Frequency, interval int, start time.Time, end *time.Time) valueobject.Recurrence {
	t.Helper()
	r, err := valueobject.NewRecurrence(f, interval, start, end)
	if err != nil {
		t.Fatalf("NewRecurrence: %v", err)
	}
	return r
}

func formatAll(dates []time.Time) []string {
	out := make([]string, len(dates))
	for i, d := range dates {
		out[i] = valueobject.FormatDate(d)
	}
	return out
}

func assertDates(t *testing.T, got []time.Time, want ...string) {
	t.Helper()
	g := formatAll(got)
	if len(g) != len(want) {
		t.Fatalf("got %v, want %v", g, want)
	}
	for i := range want {
		if g[i] != want[i] {
			t.Fatalf("got %v, want %v", g, want)
		}
	}
}

func TestWeeklyOccurrences(t *testing.T) {
	// Friday Jan 2, 2026: January has 5 Fridays, February 4.
	weekly := mustRule(t, valueobject.Weekly, 1, date(2026, 1, 2), nil)
	if n := len(weekly.Occurrences(date(2026, 1, 1), date(2026, 1, 31))); n != 5 {
		t.Errorf("weekly in January = %d, want 5", n)
	}
	assertDates(t, weekly.Occurrences(date(2026, 2, 1), date(2026, 2, 28)), "2026-02-06", "2026-02-13", "2026-02-20", "2026-02-27")

	biweekly := mustRule(t, valueobject.Weekly, 2, date(2026, 1, 2), nil)
	assertDates(t, biweekly.Occurrences(date(2026, 1, 20), date(2026, 2, 28)), "2026-01-30", "2026-02-13", "2026-02-27")
}

func TestMonthlyAnchoredOn31DoesNotDrift(t *testing.T) {
	r := mustRule(t, valueobject.Monthly, 1, date(2026, 1, 31), nil)
	assertDates(t, r.Occurrences(date(2026, 1, 1), date(2026, 5, 31)),
		"2026-01-31", "2026-02-28", "2026-03-31", "2026-04-30", "2026-05-31")
}

func TestEveryThreeMonthsAndFarRange(t *testing.T) {
	r := mustRule(t, valueobject.Monthly, 3, date(2026, 11, 15), nil)
	assertDates(t, r.Occurrences(date(2030, 1, 1), date(2030, 12, 31)), "2030-02-15", "2030-05-15", "2030-08-15", "2030-11-15")
}

func TestYearlyOnLeapDay(t *testing.T) {
	r := mustRule(t, valueobject.Yearly, 1, date(2028, 2, 29), nil)
	assertDates(t, r.Occurrences(date(2028, 1, 1), date(2032, 12, 31)),
		"2028-02-29", "2029-02-28", "2030-02-28", "2031-02-28", "2032-02-29")
}

func TestOccurrencesBoundsAndEnd(t *testing.T) {
	end := date(2026, 3, 10)
	r := mustRule(t, valueobject.Monthly, 1, date(2026, 1, 10), &end)
	// Both range ends and End are inclusive; nothing before Start.
	assertDates(t, r.Occurrences(date(2025, 1, 1), date(2027, 1, 1)), "2026-01-10", "2026-02-10", "2026-03-10")
	assertDates(t, r.Occurrences(date(2026, 2, 10), date(2026, 2, 10)), "2026-02-10")
	if got := r.Occurrences(date(2026, 2, 11), date(2026, 3, 9)); len(got) != 0 {
		t.Errorf("no occurrence expected, got %v", formatAll(got))
	}
	if !r.Includes(date(2026, 3, 10)) || r.Includes(date(2026, 4, 10)) || r.Includes(date(2026, 2, 11)) {
		t.Error("Includes is wrong")
	}
}

func TestNextOnOrAfter(t *testing.T) {
	end := date(2026, 6, 5)
	r := mustRule(t, valueobject.Monthly, 1, date(2026, 1, 5), &end)
	if d, ok := r.NextOnOrAfter(date(2026, 3, 6)); !ok || d != date(2026, 4, 5) {
		t.Errorf("NextOnOrAfter = %v, %v", d, ok)
	}
	if d, ok := r.NextOnOrAfter(date(2026, 3, 5)); !ok || d != date(2026, 3, 5) {
		t.Errorf("an occurrence on the date itself counts, got %v, %v", d, ok)
	}
	if _, ok := r.NextOnOrAfter(date(2026, 6, 6)); ok {
		t.Error("nothing after End")
	}
}

func TestSplitAtLeavesNoGapOrOverlap(t *testing.T) {
	r := mustRule(t, valueobject.Weekly, 1, date(2026, 1, 2), nil)
	before, after, err := r.SplitAt(date(2026, 2, 10)) // a Tuesday
	if err != nil {
		t.Fatalf("SplitAt: %v", err)
	}
	if *before.End != date(2026, 2, 9) || after.Start != date(2026, 2, 13) || after.End != nil {
		t.Errorf("before ends %v, after starts %v", before.End, after.Start)
	}
	whole := formatAll(r.Occurrences(date(2026, 1, 1), date(2026, 3, 31)))
	split := formatAll(append(before.Occurrences(date(2026, 1, 1), date(2026, 3, 31)), after.Occurrences(date(2026, 1, 1), date(2026, 3, 31))...))
	if len(whole) != len(split) {
		t.Fatalf("split changed the occurrences: %v vs %v", whole, split)
	}
	for i := range whole {
		if whole[i] != split[i] {
			t.Fatalf("split changed the occurrences: %v vs %v", whole, split)
		}
	}
}

func TestSplitAtErrors(t *testing.T) {
	end := date(2026, 3, 5)
	r := mustRule(t, valueobject.Monthly, 1, date(2026, 1, 5), &end)
	for name, at := range map[string]time.Time{
		"on the start":     date(2026, 1, 5),
		"before the start": date(2025, 12, 1),
		"after the end":    date(2026, 3, 6),
	} {
		if _, _, err := r.SplitAt(at); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}

func TestStoppingOnNeverExtends(t *testing.T) {
	end := date(2026, 3, 5)
	r := mustRule(t, valueobject.Monthly, 1, date(2026, 1, 5), &end)
	if stopped, err := r.StoppingOn(date(2026, 2, 20)); err != nil || *stopped.End != date(2026, 2, 20) {
		t.Errorf("StoppingOn earlier = %v, %v", stopped.End, err)
	}
	if _, err := r.StoppingOn(date(2026, 12, 31)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("stopping later than End must fail, got %v", err)
	}
	if _, err := r.StoppingOn(date(2025, 12, 31)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("stopping before Start must fail, got %v", err)
	}
}

func TestNewRecurrenceValidation(t *testing.T) {
	before := date(2025, 1, 1)
	for name, build := range map[string]func() error{
		"bad frequency": func() error { _, err := valueobject.NewRecurrence("DAILY", 1, date(2026, 1, 1), nil); return err },
		"zero interval": func() error {
			_, err := valueobject.NewRecurrence(valueobject.Weekly, 0, date(2026, 1, 1), nil)
			return err
		},
		"huge interval": func() error {
			_, err := valueobject.NewRecurrence(valueobject.Weekly, 101, date(2026, 1, 1), nil)
			return err
		},
		"no start": func() error { _, err := valueobject.NewRecurrence(valueobject.Weekly, 1, time.Time{}, nil); return err },
		"end < start": func() error {
			_, err := valueobject.NewRecurrence(valueobject.Weekly, 1, date(2026, 1, 1), &before)
			return err
		},
	} {
		if err := build(); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
