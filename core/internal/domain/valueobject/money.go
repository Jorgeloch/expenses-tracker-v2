package valueobject

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// Money is an amount in BRL stored as integer cents.
//
// It is signed so balances and projections can go negative; entities that only accept
// positive amounts (expenses, incomes) check that themselves. Floats are never used.
type Money struct {
	Cents int64
}

// NewMoney builds a Money from cents.
func NewMoney(cents int64) Money {
	return Money{Cents: cents}
}

// ParseMoney parses a decimal string with a dot separator and at most 2 decimal places,
// such as "98.16", "-3.5" or "1234". It never goes through float64.
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Money{}, domainerr.Validation("empty amount")
	}

	negative := strings.HasPrefix(s, "-")
	s = strings.TrimLeft(s, "+-")

	whole, frac, hasFrac := strings.Cut(s, ".")
	if whole == "" || (hasFrac && (frac == "" || len(frac) > 2)) {
		return Money{}, domainerr.Validation("invalid amount %q: use digits with up to 2 decimal places", s)
	}
	frac = (frac + "00")[:2]

	units, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return Money{}, domainerr.Validation("invalid amount %q", s)
	}
	cents, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return Money{}, domainerr.Validation("invalid amount %q", s)
	}

	total := units*100 + cents
	if negative {
		total = -total
	}
	return Money{Cents: total}, nil
}

// String formats the amount as a decimal with 2 places, e.g. "98.16" or "-0.05".
func (m Money) String() string {
	sign := ""
	c := m.Cents
	if c < 0 {
		sign = "-"
		c = -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}

// Add returns m + other.
func (m Money) Add(other Money) Money { return Money{Cents: m.Cents + other.Cents} }

// Sub returns m - other.
func (m Money) Sub(other Money) Money { return Money{Cents: m.Cents - other.Cents} }

// Neg returns -m.
func (m Money) Neg() Money { return Money{Cents: -m.Cents} }

// MulInt returns m multiplied by n.
func (m Money) MulInt(n int64) Money { return Money{Cents: m.Cents * n} }

// IsZero reports whether the amount is exactly zero.
func (m Money) IsZero() bool { return m.Cents == 0 }

// IsPositive reports whether the amount is greater than zero.
func (m Money) IsPositive() bool { return m.Cents > 0 }

// IsNegative reports whether the amount is less than zero.
func (m Money) IsNegative() bool { return m.Cents < 0 }

// Split divides m into n parts that add up exactly to m. The leftover cents go to the
// first parts, one each: 100.00 split in 3 gives 33.34, 33.33, 33.33.
func (m Money) Split(n int) ([]Money, error) {
	if n < 1 {
		return nil, domainerr.Validation("cannot split an amount into %d parts", n)
	}

	base := m.Cents / int64(n)
	rest := m.Cents % int64(n) // same sign as m.Cents
	step := int64(1)
	if rest < 0 {
		step, rest = -1, -rest
	}

	parts := make([]Money, n)
	for i := range parts {
		parts[i] = Money{Cents: base}
		if int64(i) < rest {
			parts[i].Cents += step
		}
	}
	return parts, nil
}
