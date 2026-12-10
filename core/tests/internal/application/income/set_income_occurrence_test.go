package income_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestSetIncomeOccurrence(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)

	if err := f.set.Execute(ctx, dto.SetIncomeOccurrenceRequestDTO{ID: s.ID, Date: "2026-03-05", Amount: ts.Ptr("6200")}); err != nil {
		t.Fatalf("set: %v", err)
	}
	// Setting it again replaces the override.
	if err := f.set.Execute(ctx, dto.SetIncomeOccurrenceRequestDTO{ID: s.ID, Date: "2026-03-05", Amount: ts.Ptr("6300")}); err != nil {
		t.Fatalf("set again: %v", err)
	}
	got := f.occurrences(t, ctx, "2026-03-01", "2026-03-31")
	if len(got) != 1 || got[0].Amount != "6300.00" || !got[0].Overridden {
		t.Errorf("March = %+v", got)
	}

	one := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Bonus", Amount: "300", Date: ts.Ptr("2026-01-20")})
	for name, in := range map[string]dto.SetIncomeOccurrenceRequestDTO{
		"not an occurrence": {ID: s.ID, Date: "2026-03-06", Skipped: true},
		"standalone income": {ID: one.ID, Date: "2026-01-20", Skipped: true},
		"amount and skip":   {ID: s.ID, Date: "2026-03-05", Skipped: true, Amount: ts.Ptr("1")},
	} {
		if err := f.set.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
