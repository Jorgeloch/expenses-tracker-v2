package valueobject_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestParseReceivableStatus(t *testing.T) {
	for _, s := range []vo.ReceivableStatus{vo.ReceivableDue, vo.ReceivableUpcoming, vo.ReceivableReceived, vo.ReceivableExpected} {
		got, err := vo.ParseReceivableStatus(string(s))
		if err != nil || got != s {
			t.Errorf("%q: got %q, %v", s, got, err)
		}
	}
	for _, bad := range []string{"due", "X", ""} {
		if _, err := vo.ParseReceivableStatus(bad); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%q: want a validation error, got %v", bad, err)
		}
	}
}
