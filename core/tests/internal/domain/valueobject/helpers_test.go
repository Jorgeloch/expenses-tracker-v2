package valueobject_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// checkParse asserts that parse accepts every valid name and rejects the others.
func checkParse[T ~string](t *testing.T, parse func(string) (T, error), valid []string, invalid ...string) {
	t.Helper()
	for _, s := range valid {
		if got, err := parse(s); err != nil || string(got) != s {
			t.Errorf("parse(%q) = %q, %v", s, got, err)
		}
	}
	for _, s := range invalid {
		if _, err := parse(s); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("parse(%q) should be a validation error, got %v", s, err)
		}
	}
}
