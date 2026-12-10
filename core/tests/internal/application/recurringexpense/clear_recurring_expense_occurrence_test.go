package recurringexpense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestClearRecurringExpenseOccurrence(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	_ = f.set.Execute(ctx, dto.SetRecurringExpenseOccurrenceRequestDTO{ID: r.ID, Date: "2026-02-10", Amount: ts.Ptr("2000")})

	if err := f.clear.Execute(ctx, r.ID, "2026-02-10"); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if got := f.occurrences(t, ctx, "2026-02-01", "2026-02-28"); len(got) != 1 || got[0].Amount != "1800.00" {
		t.Errorf("February = %+v", got)
	}
	if err := f.clear.Execute(ctx, r.ID, "2026-02-10"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("clearing twice = %v, want not found", err)
	}
}
