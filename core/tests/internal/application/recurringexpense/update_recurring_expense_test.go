package recurringexpense_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUpdateRecurringExpenseSplitMovesToACard(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, c := f.accountWithCard(t, ctx)
	r := f.rent(t, ctx)
	_ = f.set.Execute(ctx, dto.SetRecurringExpenseOccurrenceRequestDTO{ID: r.ID, Date: "2026-08-10", Amount: ts.Ptr("2000")})

	next, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{
		ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("1950"),
		BankAccountID: ts.Ptr(a.ID.String()), CardID: ts.Ptr(c.ID.String()),
	})
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if next.Recurrence.Start != "2026-07-10" || *next.CardID != c.ID.String() || next.Amount != "1950.00" {
		t.Errorf("new segment = %+v", next)
	}

	byDate := map[string]dto.RecurringExpenseOccurrenceDTO{}
	for _, o := range f.occurrences(t, ctx, "2026-06-01", "2026-08-31") {
		byDate[o.Date] = o
	}
	if june := byDate["2026-06-10"]; june.Amount != "1800.00" || june.CardID != nil {
		t.Errorf("June keeps the old values: %+v", june)
	}
	if july := byDate["2026-07-10"]; july.Amount != "1950.00" || july.CardID == nil {
		t.Errorf("July has the new values: %+v", july)
	}
	if aug := byDate["2026-08-10"]; aug.Amount != "2000.00" || !aug.Overridden {
		t.Errorf("August's override moved to the new segment: %+v", aug)
	}

	// Back to cash ("" account) from 2026-10-01 on.
	cash, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: next.ID, From: "2026-10-01", BankAccountID: ts.Ptr("")})
	if err != nil || cash.BankAccountID != nil || cash.CardID != nil {
		t.Errorf("back to cash = %+v, %v", cash, err)
	}
}

func TestUpdateRecurringExpenseErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	_, c := f.accountWithCard(t, ctx)
	r := f.rent(t, ctx)

	for name, in := range map[string]dto.UpdateRecurringExpenseRequestDTO{
		"in place after start":   {ID: r.ID, Amount: ts.Ptr("1")},
		"card without account":   {ID: r.ID, From: "2026-07-01", CardID: ts.Ptr(c.ID.String())},
		"split on the start":     {ID: r.ID, From: "2026-01-10", Amount: ts.Ptr("1")},
		"split before the start": {ID: r.ID, From: "2025-12-01", Amount: ts.Ptr("1")},
	} {
		if _, err := f.update.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
