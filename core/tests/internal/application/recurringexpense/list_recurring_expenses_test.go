package recurringexpense_test

import (
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListRecurringExpenses(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	r := f.rent(t, ctx)

	got := f.occurrences(t, ctx, "2026-01-01", "2026-03-31")
	if len(got) != 3 || got[0].Date != "2026-01-10" || got[2].Amount != "1800.00" || got[0].RecurringExpenseID != r.ID {
		t.Errorf("occurrences = %+v", got)
	}
}

func TestListRecurringExpensesCarriesTagsAndFiltersByThem(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	a, b := f.tag(t, ctx, "a", false), f.tag(t, ctx, "b", false)
	theirs := f.tag(t, other, "a", false)
	rent := f.rent(t, ctx)
	gym, err := f.create.Execute(ctx, dto.CreateRecurringExpenseRequestDTO{
		Description: "Gym", Amount: "10", Recurrence: appdto.RecurrenceDTO{Frequency: "MONTHLY", Interval: 1, Start: "2026-01-20"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: rent.ID, Tags: tagRefs(a, b)})
	_, _ = f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: gym.ID, Tags: tagRefs(a)})

	all := f.occurrences(t, ctx, "2026-01-01", "2026-02-28")
	if len(all) != 4 {
		t.Fatalf("occurrences = %d, want 4", len(all))
	}
	for _, o := range all {
		want := 2
		if o.Description == "Gym" {
			want = 1
		}
		if o.Tags == nil || len(o.Tags) != want {
			t.Errorf("%s tags = %+v, want %d", o.Description, o.Tags, want)
		}
	}

	filter := func(tags, match string) []dto.RecurringExpenseOccurrenceDTO {
		t.Helper()
		got, err := ts.Items(f.list.Execute(ctx, dto.ListRecurringExpensesRequestDTO{From: "2026-01-01", To: "2026-02-28",
			TagFilterRequestDTO: appdto.TagFilterRequestDTO{Tags: tags, TagMatch: match}}))
		if err != nil {
			t.Fatalf("filter: %v", err)
		}
		return got
	}
	if got := filter(a.ID.String(), ""); len(got) != 4 {
		t.Errorf("any(a) = %d, want 4", len(got))
	}
	if got := filter(a.ID.String()+","+b.ID.String(), "all"); len(got) != 2 || got[0].Description != "Rent" {
		t.Errorf("all(a, b) = %+v", got)
	}
	if got := filter(theirs.ID.String(), ""); len(got) != 0 {
		t.Errorf("another user's tag matches %d", len(got))
	}
	if _, err := f.list.Execute(ctx, dto.ListRecurringExpensesRequestDTO{From: "2026-01-01", To: "2026-02-28",
		TagFilterRequestDTO: appdto.TagFilterRequestDTO{TagMatch: "some"}}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("bad match = %v, want validation error", err)
	}
}
