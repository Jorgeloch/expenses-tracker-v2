package valueobject

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// ID identifies an entity. The zero value means "not assigned yet".
type ID struct {
	Value uuid.UUID
}

// GenerateID creates a new UUIDv7. v7 IDs start with a timestamp, so they sort by creation
// time, which keeps B-tree indexes compact.
func GenerateID() (ID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return ID{}, fmt.Errorf("generating id: %w", err)
	}
	return ID{Value: id}, nil
}

// FromString parses the canonical text form of a UUID, e.g. "0190f5c2-…".
func FromString(value string) (ID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return ID{}, domainerr.Validation("invalid id %q", value)
	}
	return ID{Value: parsed}, nil
}

// IDFromUUID wraps an existing uuid.UUID, e.g. one read from the database.
func IDFromUUID(value uuid.UUID) ID {
	return ID{Value: value}
}

// String returns the canonical text form of the ID.
func (id ID) String() string { return id.Value.String() }

// IsZero reports whether the ID hasn't been assigned.
func (id ID) IsZero() bool { return id.Value == uuid.Nil }
