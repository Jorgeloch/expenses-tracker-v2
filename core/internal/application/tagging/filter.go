package tagging

import (
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// MaxFilterTags caps how many tags a listing can filter by.
const MaxFilterTags = 20

// ParseFilter reads a listing's tag filter; no tags means no filter (nil). Another user's
// tag is a well-formed ID that simply matches nothing.
func ParseFilter(in dto.TagFilterRequestDTO) (*repository.TagSelection, error) {
	match, err := valueobject.ParseTagMatch(in.TagMatch)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Tags) == "" {
		return nil, nil
	}
	parts := strings.Split(in.Tags, ",")
	if len(parts) > MaxFilterTags {
		return nil, domainerr.Validation("filter by at most %d tags", MaxFilterTags)
	}
	sel := repository.TagSelection{Match: match}
	for _, p := range parts {
		id, err := ParseTagID(strings.TrimSpace(p))
		if err != nil {
			return nil, err
		}
		sel.TagIDs = append(sel.TagIDs, id)
	}
	return &sel, nil
}

func invalidTagID(s string) error {
	return domainerr.Validation("invalid tag id %q", s)
}
