package income_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestClearIncomeOccurrence(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)
	_ = f.set.Execute(ctx, dto.SetIncomeOccurrenceRequestDTO{ID: s.ID, Date: "2026-03-05", Skipped: true})
	if n := len(f.occurrences(t, ctx, "2026-03-01", "2026-03-31")); n != 0 {
		t.Fatalf("skipped occurrence listed")
	}

	if err := f.clear.Execute(ctx, s.ID, "2026-03-05"); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if n := len(f.occurrences(t, ctx, "2026-03-01", "2026-03-31")); n != 1 {
		t.Errorf("occurrence should be back, got %d", n)
	}
	if err := f.clear.Execute(ctx, s.ID, "2026-03-05"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("clearing twice = %v, want not found", err)
	}
}
