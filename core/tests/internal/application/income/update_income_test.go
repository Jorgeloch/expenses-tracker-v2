package income_test

import (
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUpdateIncomeFromADateSplitsTheSeries(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)
	// Overrides before and after the split date.
	_ = f.set.Execute(ctx, dto.SetIncomeOccurrenceRequestDTO{ID: s.ID, Date: "2026-02-05", Amount: ts.Ptr("6000")})
	_ = f.set.Execute(ctx, dto.SetIncomeOccurrenceRequestDTO{ID: s.ID, Date: "2026-05-05", Skipped: true})

	next, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, From: "2026-04-01", Amount: ts.Ptr("5500")})
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if next.ID == s.ID || next.SeriesID != s.SeriesID || next.Recurrence.Start != "2026-04-05" || next.Amount != "5500.00" {
		t.Errorf("new segment = %+v", next)
	}

	amounts := map[string]string{}
	for _, o := range f.occurrences(t, ctx, "2026-01-01", "2026-06-30") {
		amounts[o.Date] = o.Amount
	}
	want := map[string]string{
		"2026-01-05": "5000.00", "2026-02-05": "6000.00", "2026-03-05": "5000.00", // old segment, its override kept
		"2026-04-05": "5500.00", "2026-06-05": "5500.00", // new segment; May skipped (override moved)
	}
	if len(amounts) != len(want) {
		t.Fatalf("occurrences = %v, want %v", amounts, want)
	}
	for d, a := range want {
		if amounts[d] != a {
			t.Errorf("%s = %q, want %q (all: %v)", d, amounts[d], a, amounts)
		}
	}

	series, _ := ts.Items(f.series.Execute(ctx, dto.GetIncomeSeriesRequestDTO{ID: s.ID}))
	if len(series) != 2 || *series[0].Recurrence.End != "2026-03-31" {
		t.Errorf("series = %+v", series)
	}
}

func TestUpdateIncomeInPlace(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)

	// Standalone: always in place.
	one := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Bonus", Amount: "300", Date: ts.Ptr("2026-01-20")})
	if got, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: one.ID, Amount: ts.Ptr("350"), Date: ts.Ptr("2026-01-21")}); err != nil || got.Amount != "350.00" || *got.Date != "2026-01-21" {
		t.Errorf("standalone update = %+v, %v", got, err)
	}

	// A series that hasn't started (today is 2026-12-08) can be changed in place.
	future := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Contract", Amount: "1000", Recurring: true, Recurrence: rule("MONTHLY", "2027-01-10")})
	got, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: future.ID, Recurrence: rule("WEEKLY", "2027-01-08")})
	if err != nil || got.ID != future.ID || got.Recurrence.Frequency != "WEEKLY" {
		t.Errorf("future series update = %+v, %v", got, err)
	}

	// A started series can't.
	s := f.salary(t, ctx)
	if _, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, Amount: ts.Ptr("1")}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("in-place change of a started series = %v, want validation error", err)
	}
}

func TestUpdateIncomeSplitKeepsTheSeriesTagsAndDoesntRunTheRules(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, work := f.tag(t, ctx, "a", false), f.tag(t, ctx, "Work", false)
	s := f.salary(t, ctx)
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: s.ID, Tags: tagRefs(a)})
	// A rule created now would match the series, but editing never runs the rules.
	f.rule(t, ctx, "salary", work)

	next, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, From: "2026-04-01", Amount: ts.Ptr("5500")})
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Tags) != 1 || next.Tags[0].Name != "a" {
		t.Errorf("the new segment's tags = %+v, want the series' (a only)", next.Tags)
	}
	// Same for an in-place edit (a series that hasn't started).
	future := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Bonus", Amount: "1.00", Recurring: true, Recurrence: rule("MONTHLY", "2027-01-05")})
	edited, err := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: future.ID, Description: ts.Ptr("Salary raise")})
	if err != nil || len(edited.Tags) != 0 {
		t.Errorf("an edit must not run the rules: %+v, %v", edited.Tags, err)
	}
}
