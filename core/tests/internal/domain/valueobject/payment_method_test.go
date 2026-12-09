package valueobject_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestParsePaymentMethod(t *testing.T) {
	checkParse(t, valueobject.ParsePaymentMethod, []string{"CASH", "CREDIT"}, "DEBIT", "credit", "")
}
