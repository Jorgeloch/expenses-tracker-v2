package recurringexpense_test

import (
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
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

func TestUpdateRecurringExpenseSplitKeepsTheSeriesTagsAndDoesntRunTheRules(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, home := f.tag(t, ctx, "a", false), f.tag(t, ctx, "Home", false)
	r := f.rent(t, ctx)
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: tagRefs(a)})
	f.rule(t, ctx, "rent", home)

	next, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("1900")})
	if err != nil || len(next.Tags) != 1 || next.Tags[0].Name != "a" {
		t.Errorf("new segment tags = %+v, %v; want the series' (a only)", next.Tags, err)
	}
	stopped, err := f.stop.Execute(ctx, dto.StopRecurringExpenseRequestDTO{ID: next.ID, End: "2027-01-01"})
	if err != nil || len(stopped.Tags) != 1 || stopped.Tags[0].Name != "a" {
		t.Errorf("stopped tags = %+v, %v", stopped.Tags, err)
	}
}

func TestUpdateRecurringExpenseRefusesAnAmountBelowTheSharesAndSavesNothing(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu := f.tag(t, ctx, "Luiza", true)
	r := f.rent(t, ctx) // 1800.00
	fixed := "400.00"
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: []appdto.TagRefDTO{{TagID: lu.ID.String(), Share: &appdto.ShareDTO{Amount: &fixed}}}}); err != nil {
		t.Fatal(err)
	}

	// A split to 300.00 would leave a 400.00 share above the amount.
	if _, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("300")}); !errors.Is(err, domainerr.ErrValidation) {
		t.Fatalf("split below the share = %v, want validation error", err)
	}
	series, _ := ts.Items(f.series.Execute(ctx, dto.GetRecurringExpenseSeriesRequestDTO{ID: r.ID}))
	if len(series) != 1 || series[0].Amount != "1800.00" || series[0].Recurrence.End != nil {
		t.Errorf("nothing may be saved: %+v", series)
	}

	// The same amount in place, on a series that hasn't started.
	future, _ := f.create.Execute(ctx, dto.CreateRecurringExpenseRequestDTO{
		Description: "Future", Amount: "1000", Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2027-01-10"},
	})
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: future.ID, Tags: []appdto.TagRefDTO{{TagID: lu.ID.String(), Share: &appdto.ShareDTO{Amount: &fixed}}}})
	if _, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: future.ID, Amount: ts.Ptr("300")}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("in place below the share = %v, want validation error", err)
	}
	if got, _ := f.get.Execute(ctx, future.ID); got.Amount != "1000.00" {
		t.Errorf("the amount changed to %s", got.Amount)
	}

	// An amount that still fits, and an edit that doesn't touch the amount, are fine.
	if _, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: future.ID, Amount: ts.Ptr("400")}); err != nil {
		t.Errorf("amount equal to the share: %v", err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: future.ID, Description: ts.Ptr("Renamed")}); err != nil {
		t.Errorf("a rename: %v", err)
	}
}
