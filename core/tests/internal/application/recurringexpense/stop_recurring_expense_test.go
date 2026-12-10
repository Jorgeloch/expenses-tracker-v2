package recurringexpense_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestStopRecurringExpense(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	if _, err := f.stop.Execute(ctx, dto.StopRecurringExpenseRequestDTO{ID: r.ID, End: "2026-02-28"}); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if n := len(f.occurrences(t, ctx, "2026-01-01", "2026-12-31")); n != 2 {
		t.Errorf("occurrences after stop = %d, want 2", n)
	}
}
