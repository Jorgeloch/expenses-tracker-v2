package recurringexpense_test

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetRecurringExpenseSeries(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)
	next, _ := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("1950")})

	series, err := ts.Items(f.series.Execute(ctx, dto.GetRecurringExpenseSeriesRequestDTO{ID: next.ID}))
	if err != nil || len(series) != 2 || series[0].ID != r.ID || series[1].ID != next.ID {
		t.Errorf("series = %+v, %v", series, err)
	}
}

func TestGetRecurringExpenseSeriesCarriesTheTagsOnEverySegment(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.tag(t, ctx, "a", false)
	r := f.rent(t, ctx)
	if _, err := f.update.Execute(ctx, dto.UpdateRecurringExpenseRequestDTO{ID: r.ID, From: "2026-07-01", Amount: ts.Ptr("1900")}); err != nil {
		t.Fatal(err)
	}
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: r.ID, Tags: tagRefs(a)})
	series, _ := ts.Items(f.series.Execute(ctx, dto.GetRecurringExpenseSeriesRequestDTO{ID: r.ID}))
	if len(series) != 2 || len(series[0].Tags) != 1 || len(series[1].Tags) != 1 {
		t.Errorf("series = %+v", series)
	}
}
