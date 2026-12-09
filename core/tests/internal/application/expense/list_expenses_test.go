package expense_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListExpenses(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, _ := f.accountWithCard(t, ctx)
	for _, in := range []dto.CreateExpenseRequestDTO{
		{Description: "Oct cash", Amount: "1", Method: "CASH", Date: "2026-10-15"},
		{Description: "Nov credit", Amount: "2", Method: "CREDIT", Date: "2026-11-15", BankAccountID: ts.Ptr(a.ID.String())},
		{Description: "Dec cash", Amount: "3", Method: "CASH", Date: "2026-12-15"},
	} {
		if _, err := f.create.Execute(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	other, _ := ts.UserContext(t)
	_, _ = f.create.Execute(other, dto.CreateExpenseRequestDTO{Description: "Not mine", Amount: "9", Method: "CASH", Date: "2026-11-01"})

	all, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{}))
	if len(all) != 3 || all[0].Description != "Dec cash" {
		t.Errorf("all = %+v (newest first, own only)", all)
	}
	if got, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{From: "2026-11-01", To: "2026-12-31"})); len(got) != 2 {
		t.Errorf("date range = %d expenses, want 2", len(got))
	}
	if got, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{BankAccountID: a.ID.String()})); len(got) != 1 || got[0].Description != "Nov credit" {
		t.Errorf("by account = %+v", got)
	}
	if got, err := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{BankAccountID: "nope"})); err != nil || len(got) != 0 {
		t.Errorf("unknown account = %+v, %v; want empty", got, err)
	}
	if _, err := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{From: "2026-12-01", To: "2026-11-01"})); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("inverted range = %v, want validation error", err)
	}
}

func TestListExpensesLoadsTagsAndFiltersByThem(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	a, b := f.tag(t, ctx, "a", false), f.tag(t, ctx, "b", false)
	theirs := f.tag(t, other, "a", false)

	ids := map[string]string{}
	for _, d := range []string{"onlyA", "both", "none"} {
		e, err := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: d, Amount: "1", Method: "CASH", Date: "2026-11-01"})
		if err != nil {
			t.Fatal(err)
		}
		ids[d] = e.ID
	}
	set := func(id string, tags ...entity.Tag) {
		var refs []appdto.TagRefDTO
		for _, tg := range tags {
			refs = append(refs, appdto.TagRefDTO{TagID: tg.ID.String()})
		}
		if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: id, Tags: refs}); err != nil {
			t.Fatal(err)
		}
	}
	set(ids["onlyA"], a)
	set(ids["both"], a, b)

	all, _ := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{}))
	counts := map[string]int{}
	for _, e := range all {
		if e.Tags == nil {
			t.Errorf("%s: tags must never be null", e.Description)
		}
		counts[e.Description] = len(e.Tags)
	}
	if counts["onlyA"] != 1 || counts["both"] != 2 || counts["none"] != 0 {
		t.Errorf("tags per expense = %v", counts)
	}

	filter := func(tags, match string) []dto.ExpenseDTO {
		t.Helper()
		got, err := ts.Items(f.list.Execute(ctx, dto.ListExpensesRequestDTO{TagFilterRequestDTO: appdto.TagFilterRequestDTO{Tags: tags, TagMatch: match}}))
		if err != nil {
			t.Fatalf("filter %q/%q: %v", tags, match, err)
		}
		return got
	}
	if got := filter(a.ID.String(), ""); len(got) != 2 {
		t.Errorf("any(a) = %d, want 2", len(got))
	}
	if got := filter(a.ID.String()+","+b.ID.String(), "all"); len(got) != 1 || got[0].Description != "both" {
		t.Errorf("all(a, b) = %+v", got)
	}
	if got := filter(theirs.ID.String(), ""); len(got) != 0 {
		t.Errorf("another user's tag matches %d expenses, want an empty page", len(got))
	}
	for name, in := range map[string]appdto.TagFilterRequestDTO{
		"bad match":    {Tags: a.ID.String(), TagMatch: "some"},
		"malformed ID": {Tags: "nope"},
	} {
		if _, err := f.list.Execute(ctx, dto.ListExpensesRequestDTO{TagFilterRequestDTO: in}); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s = %v, want validation error", name, err)
		}
	}
	// The total counts every match, not just the page.
	page, _ := f.list.Execute(ctx, dto.ListExpensesRequestDTO{
		TagFilterRequestDTO: appdto.TagFilterRequestDTO{Tags: a.ID.String()}, PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(1)},
	})
	if page.TotalItems != 2 || page.TotalPages != 2 || len(page.Items) != 1 {
		t.Errorf("page = %+v", page)
	}
}
