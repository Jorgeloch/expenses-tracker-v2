package recurringexpense_test

import (
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListRecurringExpenses(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)

	got := f.occurrences(t, ctx, "2026-01-01", "2026-03-31")
	if len(got) != 3 || got[0].Date != "2026-01-10" || got[2].Amount != "1800.00" || got[0].RecurringExpenseID != r.ID {
		t.Errorf("occurrences = %+v", got)
	}
}
