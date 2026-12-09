package report_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetTagReportTotalsPerTag(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	food, trip, luiza := f.tag(t, ctx, "Food", false), f.tag(t, ctx, "Trip", false), f.tag(t, ctx, "Luiza", true)
	f.tag(t, ctx, "Idle", false)
	f.cash(t, ctx, "100.00", "2026-12-01", "PURCHASE", food.ID, trip.ID) // overlaps in two tags
	f.cash(t, ctx, "30.00", "2026-12-02", "REFUND", food.ID)             // refunds subtract
	f.cash(t, ctx, "50.00", "2026-12-03", "PURCHASE", luiza.ID)
	f.cash(t, ctx, "999.00", "2026-11-03", "PURCHASE", food.ID) // outside the default range
	f.income(t, ctx, "20.00", "2026-12-04", luiza.ID)

	page, err := f.report.Execute(ctx, dto.GetTagReportRequestDTO{})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][2]string{ // expenses, incomes
		"Food": {"70.00", "0.00"}, "Trip": {"100.00", "0.00"}, "Luiza": {"50.00", "20.00"}, "Idle": {"0.00", "0.00"},
	}
	if page.TotalItems != 4 || len(page.Items) != 4 {
		t.Fatalf("page = %+v", page)
	}
	names := []string{"Food", "Idle", "Luiza", "Trip"}
	for i, item := range page.Items {
		w := want[item.Name]
		if item.Name != names[i] || item.Expenses != w[0] || item.Incomes != w[1] || item.IsPerson != (item.Name == "Luiza") {
			t.Errorf("item %d = %+v, want %v", i, item, w)
		}
	}
	wide, _ := f.report.Execute(ctx, dto.GetTagReportRequestDTO{From: "2026-11", To: "2026-12"})
	if wide.Items[0].Name != "Food" || wide.Items[0].Expenses != "1069.00" {
		t.Errorf("November to December: %+v", wide.Items[0])
	}
}

func TestGetTagReportPagedAndScoped(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	a, _ := f.tag(t, ctx, "A", false), f.tag(t, ctx, "B", false)
	theirs := f.tag(t, other, "A", false)
	f.cash(t, ctx, "10.00", "2026-12-01", "PURCHASE", a.ID)
	f.cash(t, other, "500.00", "2026-12-01", "PURCHASE", theirs.ID)

	page, err := f.report.Execute(ctx, dto.GetTagReportRequestDTO{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(1)}})
	if err != nil || page.TotalItems != 2 || page.TotalPages != 2 || len(page.Items) != 1 || page.Items[0].Expenses != "10.00" {
		t.Errorf("page = %+v, %v", page, err)
	}
}

func TestGetTagReportErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	invalid := []dto.GetTagReportRequestDTO{
		{From: "2026-13"}, {To: "nope"}, {From: "2026-12", To: "2026-11"},
		{To: "2027-12"}, // current (2026-12) + 12 is past the horizon
		{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(500)}},
	}
	for _, in := range invalid {
		if _, err := f.report.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%+v = %v, want validation error", in, err)
		}
	}
	if _, err := f.report.Execute(ctx, dto.GetTagReportRequestDTO{From: "2026-12", To: "2027-11"}); err != nil {
		t.Errorf("the horizon itself is allowed: %v", err)
	}
	if _, err := f.report.Execute(t.Context(), dto.GetTagReportRequestDTO{}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("no actor = %v", err)
	}
}
