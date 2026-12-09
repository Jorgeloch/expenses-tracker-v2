package valueobject_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestGenerateID(t *testing.T) {
	id, err := valueobject.GenerateID()
	if err != nil || id.IsZero() {
		t.Fatalf("GenerateID() = %v, %v", id, err)
	}
	if id.Value.Version() != 7 {
		t.Errorf("GenerateID() version = %d, want 7", id.Value.Version())
	}
}

func TestFromString(t *testing.T) {
	id, _ := valueobject.GenerateID()
	parsed, err := valueobject.FromString(id.String())
	if err != nil || parsed != id {
		t.Errorf("FromString(String()) round trip = %v, %v", parsed, err)
	}
	if _, err := valueobject.FromString("not-a-uuid"); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("FromString(invalid) should be a validation error, got %v", err)
	}
}
