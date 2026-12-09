package service_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestExpandOccurrences(t *testing.T) {
	rule, _ := valueobject.NewRecurrence(valueobject.Monthly, 1, date(2026, 1, 5), nil)
	bonus := valueobject.NewMoney(620000)
	overrides := []entity.OccurrenceOverride{
		{Date: date(2026, 2, 5), Amount: &bonus},
		{Date: date(2026, 3, 5), Skipped: true},
		{Date: date(2026, 3, 6), Skipped: true}, // not an occurrence: ignored
	}

	got := service.ExpandOccurrences(rule, valueobject.NewMoney(500000), overrides, date(2026, 1, 1), date(2026, 4, 30))
	want := []struct {
		date       string
		cents      int64
		overridden bool
	}{{"2026-01-05", 500000, false}, {"2026-02-05", 620000, true}, {"2026-04-05", 500000, false}}
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences: %+v", len(got), got)
	}
	for i, o := range got {
		if valueobject.FormatDate(o.Date) != want[i].date || o.Amount.Cents != want[i].cents || o.Overridden != want[i].overridden {
			t.Errorf("occurrence %d = %+v", i, o)
		}
	}
}
