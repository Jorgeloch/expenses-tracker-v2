package income_test

import (
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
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

func TestListIncomesCarriesTagsAndFiltersByThem(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	a, b := f.tag(t, ctx, "a", false), f.tag(t, ctx, "b", false)
	theirs := f.tag(t, other, "a", false)
	salary := f.salary(t, ctx)
	gift := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Gift", Amount: "10.00", Date: ts.Ptr("2026-02-10")})
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: salary.ID, Tags: tagRefs(a, b)})
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: gift.ID, Tags: tagRefs(a)})

	all := f.occurrences(t, ctx, "2026-01-01", "2026-03-31")
	if len(all) != 4 {
		t.Fatalf("occurrences = %d, want 3 salaries and the gift", len(all))
	}
	for _, o := range all {
		want := 2
		if o.Description == "Gift" {
			want = 1
		}
		if o.Tags == nil || len(o.Tags) != want {
			t.Errorf("%s %s tags = %+v, want %d (series tags)", o.Description, o.Date, o.Tags, want)
		}
	}

	filter := func(tags, match string, from, to string) []dto.IncomeOccurrenceDTO {
		t.Helper()
		got, err := ts.Items(f.list.Execute(ctx, dto.ListIncomesRequestDTO{From: from, To: to,
			TagFilterRequestDTO: appdto.TagFilterRequestDTO{Tags: tags, TagMatch: match}}))
		if err != nil {
			t.Fatalf("filter: %v", err)
		}
		return got
	}
	if got := filter(a.ID.String(), "", "2026-01-01", "2026-03-31"); len(got) != 4 {
		t.Errorf("any(a) = %d, want 4", len(got))
	}
	if got := filter(a.ID.String()+","+b.ID.String(), "all", "2026-01-01", "2026-03-31"); len(got) != 3 {
		t.Errorf("all(a, b) = %d, want the 3 salaries", len(got))
	}
	if got := filter(b.ID.String(), "", "2026-01-01", "2026-03-31"); len(got) != 3 || got[0].Description != "Salary" {
		t.Errorf("any(b) = %+v", got)
	}
	if got := filter(theirs.ID.String(), "", "2026-01-01", "2026-03-31"); len(got) != 0 {
		t.Errorf("another user's tag matches %d", len(got))
	}
	for name, in := range map[string]appdto.TagFilterRequestDTO{
		"bad match": {Tags: a.ID.String(), TagMatch: "some"}, "malformed": {Tags: "x"},
	} {
		if _, err := f.list.Execute(ctx, dto.ListIncomesRequestDTO{From: "2026-01-01", To: "2026-03-31", TagFilterRequestDTO: in}); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s = %v, want validation error", name, err)
		}
	}
}
