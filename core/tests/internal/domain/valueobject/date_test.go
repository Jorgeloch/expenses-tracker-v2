package valueobject_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func TestParseDate(t *testing.T) {
	got, err := valueobject.ParseDate("2026-02-28")
	if err != nil || got != date(2026, time.February, 28) {
		t.Errorf("ParseDate = %v, %v", got, err)
	}
	for _, bad := range []string{"2026-02-30", "28/02/2026", "", "2026-2-1"} {
		if _, err := valueobject.ParseDate(bad); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("ParseDate(%q) should be a validation error, got %v", bad, err)
		}
	}
	if s := valueobject.FormatDate(date(2026, time.March, 5)); s != "2026-03-05" {
		t.Errorf("FormatDate = %q", s)
	}
}

func TestDateOfAndDaysIn(t *testing.T) {
	brt := time.FixedZone("BRT", -3*3600)
	if got := valueobject.DateOf(time.Date(2026, 11, 8, 23, 30, 0, 0, brt)); got != date(2026, time.November, 8) {
		t.Errorf("DateOf keeps the calendar day of its zone, got %v", got)
	}
	for _, tt := range []struct {
		y    int
		m    time.Month
		days int
	}{{2026, time.February, 28}, {2028, time.February, 29}, {2026, time.April, 30}, {2026, time.December, 31}} {
		if got := valueobject.DaysIn(tt.y, tt.m); got != tt.days {
			t.Errorf("DaysIn(%d, %s) = %d, want %d", tt.y, tt.m, got, tt.days)
		}
	}
}
