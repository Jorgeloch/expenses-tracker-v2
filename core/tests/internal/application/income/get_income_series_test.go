package income_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetIncomeSeriesFromAnySegment(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	s := f.salary(t, ctx)
	second, _ := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: s.ID, From: "2026-04-01", Amount: ts.Ptr("5500")})
	third, _ := f.update.Execute(ctx, dto.UpdateIncomeRequestDTO{ID: second.ID, From: "2026-08-01", Amount: ts.Ptr("6000")})

	series, err := ts.Items(f.series.Execute(ctx, dto.GetIncomeSeriesRequestDTO{ID: third.ID}))
	if err != nil || len(series) != 3 {
		t.Fatalf("series = %+v, %v", series, err)
	}
	for i, want := range []string{"5000.00", "5500.00", "6000.00"} {
		if series[i].Amount != want {
			t.Errorf("segment %d amount = %s, want %s", i, series[i].Amount, want)
		}
	}
}
