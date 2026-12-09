package application

import (
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ParseResourceID parses the ID of a resource named in a request (path or body). A
// malformed ID can't exist, so it is reported as domainerr.ErrNotFound, like any unknown ID.
func ParseResourceID(s, resource string) (valueobject.ID, error) {
	id, err := valueobject.FromString(s)
	if err != nil {
		return valueobject.ID{}, fmt.Errorf("%w: %s", domainerr.ErrNotFound, resource)
	}
	return id, nil
}

// ParseOptionalResourceID is ParseResourceID for optional references: nil or "" give nil.
func ParseOptionalResourceID(s *string, resource string) (*valueobject.ID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := ParseResourceID(*s, resource)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
