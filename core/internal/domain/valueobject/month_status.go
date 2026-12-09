package valueobject

import "time"

// MonthStatus says whether a projected month is already over, the current one, or a
// forecast.
type MonthStatus string

const (
	PastMonth    MonthStatus = "PAST"
	CurrentMonth MonthStatus = "CURRENT"
	FutureMonth  MonthStatus = "FUTURE"
)

// MonthStatusOf places month relative to the month of today.
func MonthStatusOf(month YearMonth, today time.Time) MonthStatus {
	switch current := NewYearMonthFromDate(today); {
	case month.Before(current):
		return PastMonth
	case month.After(current):
		return FutureMonth
	default:
		return CurrentMonth
	}
}
