package income_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListIncomesExpandsOccurrences(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.salary(t, ctx)
	// Weekly freelance payment on Fridays: 5 in January 2026.
	f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Freelance", Amount: "800", Recurring: true, Recurrence: rule("WEEKLY", "2026-01-02")})
	f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Bonus", Amount: "300", Date: ts.Ptr("2026-01-20")})
	f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Outside", Amount: "1", Date: ts.Ptr("2026-02-20")})

	got := f.occurrences(t, ctx, "2026-01-01", "2026-01-31")
	counts := map[string]int{}
	for _, o := range got {
		counts[o.Description]++
	}
	if counts["Salary"] != 1 || counts["Freelance"] != 5 || counts["Bonus"] != 1 || counts["Outside"] != 0 {
		t.Errorf("counts = %v", counts)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Date < got[i-1].Date {
			t.Fatalf("occurrences must be ordered by date: %+v", got)
		}
	}

	other, _ := ts.UserContext(t)
	if mine := f.occurrences(t, other, "2026-01-01", "2026-01-31"); len(mine) != 0 {
		t.Errorf("another user sees %d occurrences", len(mine))
	}
}

func TestListIncomesNeedsAValidRange(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	for name, in := range map[string]dto.ListIncomesRequestDTO{
		"missing":  {From: "2026-01-01"},
		"inverted": {From: "2026-02-01", To: "2026-01-01"},
		"too long": {From: "2026-01-01", To: "2037-01-02"},
	} {
		if _, err := f.list.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
