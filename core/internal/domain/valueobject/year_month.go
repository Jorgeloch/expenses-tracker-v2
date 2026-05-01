package valueobject

import (
	"fmt"
	"time"
)

type YearMonth struct {
	Year  uint64
	Month uint8
}

func NewYearMonth(year uint64, month uint8) (YearMonth, error) {
	if month < 1 || month > 12 {
		return YearMonth{}, fmt.Errorf("invalid month: %d", month)
	}

	return YearMonth{
		Year:  year,
		Month: month,
	}, nil
}

func NewYearMonthFromDate(date time.Time) YearMonth {
	return YearMonth{
		Year:  uint64(date.Year()),
		Month: uint8(date.Month()),
	}
}

func (ym YearMonth) AddMonths(n_months uint64) YearMonth {
	year := ym.Year
	month := ym.Month

	for n_months > 12 {
		n_months -= 12
		year++
	}

	month += uint8(n_months)

	if month > 12 {
		month -= 12
		year++
	}

	return YearMonth{
		Year:  year,
		Month: month,
	}
}
