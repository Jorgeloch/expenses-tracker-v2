package persistence

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

// shareColumns maps an optional valueobject.Share to its two nullable columns.
type shareColumns struct {
	ShareBps         *int
	ShareAmountCents *int64
}

func newShareColumns(s *valueobject.Share) shareColumns {
	switch {
	case s == nil:
		return shareColumns{}
	case s.IsPercent():
		bps := s.Bps
		return shareColumns{ShareBps: &bps}
	default:
		cents := s.Amount.Cents
		return shareColumns{ShareAmountCents: &cents}
	}
}

func (c shareColumns) toShare() *valueobject.Share {
	switch {
	case c.ShareBps != nil:
		return &valueobject.Share{Bps: *c.ShareBps}
	case c.ShareAmountCents != nil:
		amount := valueobject.NewMoney(*c.ShareAmountCents)
		return &valueobject.Share{Amount: &amount}
	default:
		return nil
	}
}
