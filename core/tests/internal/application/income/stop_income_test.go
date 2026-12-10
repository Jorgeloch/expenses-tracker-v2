package income_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestStopIncome(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)

	got, err := f.stop.Execute(ctx, dto.StopIncomeRequestDTO{ID: s.ID, End: "2026-03-31"})
	if err != nil || *got.Recurrence.End != "2026-03-31" {
		t.Fatalf("stop = %+v, %v", got, err)
	}
	if n := len(f.occurrences(t, ctx, "2026-01-01", "2026-12-31")); n != 3 {
		t.Errorf("occurrences after stop = %d, want 3", n)
	}
	if _, err := f.stop.Execute(ctx, dto.StopIncomeRequestDTO{ID: s.ID, End: "2026-06-30"}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("stopping later than the end = %v, want validation error", err)
	}
}
