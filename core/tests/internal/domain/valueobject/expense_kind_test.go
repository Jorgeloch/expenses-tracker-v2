package valueobject_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestParseExpenseKind(t *testing.T) {
	checkParse(t, valueobject.ParseExpenseKind, []string{"PURCHASE", "FEE", "REFUND"}, "compra", "PAYMENT", "")
}
