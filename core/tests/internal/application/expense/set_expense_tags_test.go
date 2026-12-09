package expense_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestSetExpenseTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu, plain := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "plain", false)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "X", Amount: "10.00", Method: "CASH", Date: "2026-11-01"})
	pct := "40"

	got, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{
		{TagID: lu.ID.String(), Share: &appdto.ShareDTO{Percent: &pct}}, {TagID: plain.ID.String()},
	}})
	if err != nil || got.ID != e.ID || got.Amount != "10.00" || len(got.Tags) != 2 {
		t.Fatalf("set = %+v, %v; want the expense with its tags", got, err)
	}
	if got.Tags[0].Name != "Luiza" || got.Tags[0].Source != "MANUAL" || *got.Tags[0].Share.Percent != "40.00" {
		t.Errorf("tags = %+v", got.Tags)
	}
	cleared, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{}})
	if err != nil || cleared.Tags == nil || len(cleared.Tags) != 0 {
		t.Errorf("[] clears the tags: %#v, %v", cleared.Tags, err)
	}
}

func TestSetExpenseTagsErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	lu, ze := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "Ze", true)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "X", Amount: "10.00", Method: "CASH", Date: "2026-11-01"})
	sixty := "60"
	share := &appdto.ShareDTO{Percent: &sixty}

	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{
		{TagID: lu.ID.String(), Share: share}, {TagID: ze.ID.String(), Share: share},
	}}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("overflowing shares = %v, want validation error", err)
	}
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing tags = %v, want validation error", err)
	}
	if _, err := f.setTags.Execute(other, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{}}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's expense = %v, want not found", err)
	}
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: "nope", Tags: []appdto.TagRefDTO{}}); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
	if got, _ := f.get.Execute(ctx, e.ID); len(got.Tags) != 0 {
		t.Errorf("a failed set changed the tags: %+v", got.Tags)
	}
}

func TestSetExpenseTagsDismissesRemovedRuleTags(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	tag := f.tag(t, ctx, "Transport", false)
	f.rule(t, ctx, "uber", tag)
	e, _ := f.create.Execute(ctx, dto.CreateExpenseRequestDTO{Description: "uber", Amount: "10.00", Method: "CASH", Date: "2026-11-01"})
	if len(e.Tags) != 1 {
		t.Fatalf("setup: %+v", e.Tags)
	}
	if _, err := f.setTags.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: []appdto.TagRefDTO{}}); err != nil {
		t.Fatal(err)
	}
	// Re-running the rules (as apply would) doesn't bring it back.
	item := tagging.ExpenseItem(entity.Expense{ID: ts.MustID(t, e.ID), Description: "uber", Amount: valueobject.NewMoney(1000)})
	counts, err := ts.NewTagger(f.repos).Refresh(ctx, user, []tagging.Item{item})
	if err != nil || counts.Added != 0 {
		t.Errorf("refresh = %+v, %v", counts, err)
	}
	if got, _ := f.get.Execute(ctx, e.ID); len(got.Tags) != 0 {
		t.Errorf("tags = %+v", got.Tags)
	}
}
