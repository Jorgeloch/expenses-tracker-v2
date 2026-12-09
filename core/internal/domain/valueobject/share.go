package valueobject

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"

// WholeBps is 100% in basis points.
const WholeBps = 10000

// Share is the part of an expense a person owes: either a percentage, in basis points
// (5000 = 50%), or a fixed Amount. A missing share (a nil *Share) means the whole amount.
type Share struct {
	// Bps is the percentage in basis points, 1 to 10000; zero when Amount is set.
	Bps int
	// Amount is a fixed amount, always positive; nil for a percentage.
	Amount *Money
}

// PercentShare builds a share of bps basis points (1 to 10000).
func PercentShare(bps int) (Share, error) {
	if bps < 1 || bps > WholeBps {
		return Share{}, domainerr.Validation("a share percentage must be greater than 0 and at most 100")
	}
	return Share{Bps: bps}, nil
}

// AmountShare builds a share of a fixed, positive amount.
func AmountShare(amount Money) (Share, error) {
	if !amount.IsPositive() {
		return Share{}, domainerr.Validation("a share amount must be greater than zero")
	}
	return Share{Amount: &amount}, nil
}

// ParseShare reads a share given as a percentage ("50", "33.33") or as an amount
// ("40.00"). Giving neither returns nil (the whole amount); giving both is invalid.
func ParseShare(percent, amount *string) (*Share, error) {
	switch {
	case percent != nil && amount != nil:
		return nil, domainerr.Validation("give a share as a percent or as an amount, not both")
	case percent != nil:
		// A percentage with 2 decimals is a whole number of basis points, the same way
		// "98.16" is a whole number of cents.
		p, err := ParseMoney(*percent)
		if err != nil {
			return nil, domainerr.Validation("invalid share percent %q: use a number with up to 2 decimal places", *percent)
		}
		s, err := PercentShare(int(min(max(p.Cents, -1), WholeBps+1)))
		return &s, err
	case amount != nil:
		m, err := ParseMoney(*amount)
		if err != nil {
			return nil, err
		}
		s, err := AmountShare(m)
		return &s, err
	default:
		return nil, nil
	}
}

// IsPercent says whether the share is a percentage.
func (s Share) IsPercent() bool { return s.Amount == nil }

// Percent formats a percentage share ("50.00"); it is meaningless for an amount share.
func (s Share) Percent() string { return NewMoney(int64(s.Bps)).String() }

// Equal compares two shares.
func (s Share) Equal(o Share) bool {
	if s.IsPercent() || o.IsPercent() {
		return s.IsPercent() == o.IsPercent() && s.Bps == o.Bps
	}
	return *s.Amount == *o.Amount
}

// ShareOf is how much of total the share s stands for: the fixed amount, or the
// percentage rounded to the nearest cent. A nil share is the whole total.
func ShareOf(s *Share, total Money) Money {
	switch {
	case s == nil:
		return total
	case !s.IsPercent():
		return *s.Amount
	default:
		return NewMoney((total.Cents*int64(s.Bps) + WholeBps/2) / WholeBps)
	}
}

// SameShare compares two optional shares.
func SameShare(a, b *Share) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}
