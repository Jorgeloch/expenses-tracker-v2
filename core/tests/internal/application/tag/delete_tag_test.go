package tag_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteTag(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	doomed, kept := f.mustCreate(t, ctx, "doomed", false), f.mustCreate(t, ctx, "kept", false)
	doomedID, keptID := ts.MustID(t, doomed.ID), ts.MustID(t, kept.ID)

	// The tag is on one item of each kind, together with another tag.
	kinds := []valueobject.TaggedKind{valueobject.TaggedExpense, valueobject.TaggedIncome, valueobject.TaggedRecurringExpense}
	items := map[valueobject.TaggedKind]valueobject.ID{}
	for _, k := range kinds {
		item, _ := valueobject.GenerateID()
		items[k] = item
		a, _ := entity.NewTagAssignment(user, k, item, doomedID, valueobject.TagManual, nil, nil)
		b, _ := entity.NewTagAssignment(user, k, item, keptID, valueobject.TagManual, nil, nil)
		_ = f.repos.TagAssignments.Create(ctx, []entity.TagAssignment{a, b})
	}
	onlyDoomed := f.rule(t, ctx, user, []valueobject.ID{doomedID}, nil)
	both := f.rule(t, ctx, user, []valueobject.ID{doomedID, keptID}, nil)

	if err := f.delete.Execute(ctx, doomed.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.get.Execute(ctx, doomed.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("the tag is still there: %v", err)
	}
	for _, k := range kinds {
		got, _ := f.repos.TagAssignments.ListByItems(ctx, user, k, []valueobject.ID{items[k]})
		if len(got) != 1 || got[0].TagID != keptID {
			t.Errorf("%s: assignments after delete = %+v, want only the kept tag", k, got)
		}
		if d, _ := f.repos.TagAssignments.ListDismissed(ctx, user, k, []valueobject.ID{items[k]}); len(d) != 0 {
			t.Errorf("%s: deleting a tag must not dismiss anything", k)
		}
	}
	got, _ := f.repos.TagRules.FindByID(ctx, user, onlyDoomed.ID)
	if got.Enabled || len(got.Actions) != 0 {
		t.Errorf("a rule left empty must be disabled: %+v", got)
	}
	got, _ = f.repos.TagRules.FindByID(ctx, user, both.ID)
	if !got.Enabled || len(got.Actions) != 1 || got.Actions[0].TagID != keptID {
		t.Errorf("a rule with other actions stays enabled: %+v", got)
	}
	if page, _ := f.repos.TagRules.ListByUser(ctx, user, repository.All); page.Total != 2 {
		t.Errorf("rules must not be deleted, only edited: %d", page.Total)
	}
}

func TestDeleteTagErrors(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	mine := f.mustCreate(t, ctx, "mine", false)
	if err := f.delete.Execute(other, mine.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's tag = %v, want not found", err)
	}
	if err := f.delete.Execute(ctx, "nope"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
	if _, err := f.get.Execute(ctx, mine.ID); err != nil {
		t.Errorf("the tag was deleted by someone else: %v", err)
	}
}
