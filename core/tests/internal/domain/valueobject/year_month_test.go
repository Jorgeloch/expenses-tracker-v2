package valueobject_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func ym(year int, month time.Month) valueobject.YearMonth {
	return valueobject.YearMonth{Year: year, Month: month}
}

func TestYearMonthAddMonths(t *testing.T) {
	tests := []struct {
		from valueobject.YearMonth
		n    int
		want string
	}{
		{ym(2026, time.November), 1, "2026-12"},
		{ym(2026, time.November), 2, "2027-01"},
		{ym(2026, time.December), 12, "2027-12"},
		{ym(2026, time.December), 13, "2028-01"},
		{ym(2026, time.January), 24, "2028-01"},
		{ym(2026, time.January), -1, "2025-12"},
		{ym(2026, time.March), -14, "2025-01"},
		{ym(2026, time.March), 0, "2026-03"},
	}
	for _, tt := range tests {
		if got := tt.from.AddMonths(tt.n).String(); got != tt.want {
			t.Errorf("%s.AddMonths(%d) = %s, want %s", tt.from, tt.n, got, tt.want)
		}
	}
}

func TestParseYearMonth(t *testing.T) {
	got, err := valueobject.ParseYearMonth("2026-11")
	if err != nil || got != ym(2026, time.November) {
		t.Errorf("ParseYearMonth(2026-11) = %v, %v", got, err)
	}
	for _, bad := range []string{"2026-13", "2026-1", "11/2026", ""} {
		if _, err := valueobject.ParseYearMonth(bad); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("ParseYearMonth(%q) should be a validation error, got %v", bad, err)
		}
	}
}

func TestYearMonthRangeAndCompare(t *testing.T) {
	from, to := ym(2026, time.November), ym(2027, time.February)
	got := valueobject.YearMonthRange(from, to)
	want := []string{"2026-11", "2026-12", "2027-01", "2027-02"}
	if len(got) != len(want) {
		t.Fatalf("range length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Errorf("range[%d] = %s, want %s", i, got[i], want[i])
		}
	}
	if len(valueobject.YearMonthRange(to, from)) != 0 {
		t.Error("an inverted range should be empty")
	}
	if !from.Before(to) || !to.After(from) || from.Compare(from) != 0 {
		t.Error("Compare is wrong")
	}
	if d := to.FirstDay(); d != time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC) {
		t.Errorf("FirstDay = %v", d)
	}
}
