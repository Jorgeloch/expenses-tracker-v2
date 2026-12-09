package recurringexpense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestSetRecurringExpenseOccurrence(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)

	if err := f.set.Execute(ctx, dto.SetRecurringExpenseOccurrenceRequestDTO{ID: r.ID, Date: "2026-02-10", Skipped: true}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if n := len(f.occurrences(t, ctx, "2026-02-01", "2026-02-28")); n != 0 {
		t.Errorf("skipped occurrence still listed")
	}
	if err := f.set.Execute(ctx, dto.SetRecurringExpenseOccurrenceRequestDTO{ID: r.ID, Date: "2026-02-11", Skipped: true}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("not an occurrence = %v, want validation error", err)
	}
}
