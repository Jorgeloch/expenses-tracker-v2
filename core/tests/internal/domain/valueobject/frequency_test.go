package valueobject_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestParseFrequency(t *testing.T) {
	checkParse(t, valueobject.ParseFrequency, []string{"WEEKLY", "MONTHLY", "YEARLY"}, "DAILY", "monthly", "")
}
