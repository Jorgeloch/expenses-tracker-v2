package tagging

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ParseShare reads an optional share.
func ParseShare(in *dto.ShareDTO) (*valueobject.Share, error) {
	if in == nil {
		return nil, nil
	}
	return valueobject.ParseShare(in.Percent, in.Amount)
}

// ToShareDTO formats an optional share.
func ToShareDTO(s *valueobject.Share) *dto.ShareDTO {
	switch {
	case s == nil:
		return nil
	case s.IsPercent():
		p := s.Percent()
		return &dto.ShareDTO{Percent: &p}
	default:
		a := s.Amount.String()
		return &dto.ShareDTO{Amount: &a}
	}
}

// ParseTagID reads a tag ID given in a request body or query; a malformed one is a
// validation error (unlike a path ID, which is a 404).
func ParseTagID(s string) (valueobject.ID, error) {
	id, err := valueobject.FromString(s)
	if err != nil {
		return valueobject.ID{}, invalidTagID(s)
	}
	return id, nil
}
