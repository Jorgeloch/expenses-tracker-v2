package valueobject_test

import (
	"testing"
	"time"

	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestMonthStatusOf(t *testing.T) {
	today := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	cases := map[vo.YearMonth]vo.MonthStatus{
		{Year: 2026, Month: time.November}: vo.PastMonth,
		{Year: 2025, Month: time.December}: vo.PastMonth,
		{Year: 2026, Month: time.December}: vo.CurrentMonth,
		{Year: 2027, Month: time.January}:  vo.FutureMonth,
	}
	for month, want := range cases {
		if got := vo.MonthStatusOf(month, today); got != want {
			t.Errorf("%s: %s, want %s", month, got, want)
		}
	}
}
