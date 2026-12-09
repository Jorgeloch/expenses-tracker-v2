package testsupport_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// These tests keep the fakes honest about the behaviour the real repositories have and the
// application tests rely on.

func TestFakeTagNamesAreUniquePerUserIgnoringCase(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	ctx2, you := ts.UserContext(t)
	first, _ := entity.NewTag(me, "Ágata", "", false)
	if err := r.Tags.Create(ctx, first); err != nil {
		t.Fatal(err)
	}
	dup, _ := entity.NewTag(me, "ÁGATA", "", false)
	if err := r.Tags.Create(ctx, dup); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("duplicate name: %v", err)
	}
	theirs, _ := entity.NewTag(you, "Ágata", "", false)
	if err := r.Tags.Create(ctx2, theirs); err != nil {
		t.Errorf("another user's tag with the same name: %v", err)
	}
	_ = r.Tags.SoftDelete(ctx, me, first.ID)
	if err := r.Tags.Create(ctx, dup); err != nil {
		t.Errorf("the name is free after a soft delete: %v", err)
	}
}

func TestFakeItemsWithTags(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	_, you := ts.UserContext(t)
	a, _ := valueobject.GenerateID()
	b, _ := valueobject.GenerateID()
	only, _ := valueobject.GenerateID()
	both, _ := valueobject.GenerateID()
	kind := valueobject.TaggedIncome
	add := func(user, item, tag valueobject.ID) {
		x, _ := entity.NewTagAssignment(user, kind, item, tag, valueobject.TagManual, nil, nil)
		if err := r.TagAssignments.Create(ctx, []entity.TagAssignment{x}); err != nil {
			t.Fatal(err)
		}
	}
	add(me, only, a)
	add(me, both, a)
	add(me, both, b)

	any, _ := r.TagAssignments.ItemsWithTags(ctx, me, kind, repository.TagSelection{TagIDs: []valueobject.ID{a, b}, Match: valueobject.MatchAnyTag})
	all, _ := r.TagAssignments.ItemsWithTags(ctx, me, kind, repository.TagSelection{TagIDs: []valueobject.ID{a, b}, Match: valueobject.MatchAllTags})
	dups, _ := r.TagAssignments.ItemsWithTags(ctx, me, kind, repository.TagSelection{TagIDs: []valueobject.ID{a, a}, Match: valueobject.MatchAllTags})
	others, _ := r.TagAssignments.ItemsWithTags(ctx, you, kind, repository.TagSelection{TagIDs: []valueobject.ID{a}})
	if len(any) != 2 || !slices.Equal(all, []valueobject.ID{both}) || len(dups) != 2 || len(others) != 0 {
		t.Errorf("any=%v all=%v dups=%v others=%v", any, all, dups, others)
	}
}

func TestFakeDismissals(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	_, you := ts.UserContext(t)
	tag, _ := valueobject.GenerateID()
	item, _ := valueobject.GenerateID()
	kind := valueobject.TaggedExpense
	x, _ := entity.NewTagAssignment(me, kind, item, tag, valueobject.TagManual, nil, nil)
	_ = r.TagAssignments.Create(ctx, []entity.TagAssignment{x})
	_ = r.TagAssignments.Remove(ctx, me, []valueobject.ID{x.ID}, true)

	if d, _ := r.TagAssignments.ListDismissed(ctx, me, kind, []valueobject.ID{item}); len(d) != 1 {
		t.Fatalf("dismissed = %d, want 1", len(d))
	}
	// Another user's assignment of the same item and tag doesn't clear it.
	y, _ := entity.NewTagAssignment(you, kind, item, tag, valueobject.TagManual, nil, nil)
	if err := r.TagAssignments.Create(ctx, []entity.TagAssignment{y}); err != nil {
		t.Fatalf("another user's assignment must not conflict: %v", err)
	}
	if d, _ := r.TagAssignments.ListDismissed(ctx, me, kind, []valueobject.ID{item}); len(d) != 1 {
		t.Errorf("another user's Create cleared the dismissal")
	}
	z, _ := entity.NewTagAssignment(me, kind, item, tag, valueobject.TagManual, nil, nil)
	_ = r.TagAssignments.Create(ctx, []entity.TagAssignment{z})
	if d, _ := r.TagAssignments.ListDismissed(ctx, me, kind, []valueobject.ID{item}); len(d) != 0 {
		t.Errorf("adding the tag again must clear the dismissal, got %d", len(d))
	}
}

func TestFakeDetachRulesAndRuleCascade(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	tag, _ := valueobject.GenerateID()
	item, _ := valueobject.GenerateID()
	acc, _ := valueobject.GenerateID()
	cond, _ := valueobject.NewDescriptionCondition("CONTAINS", "x")
	name := "r"
	rule, _ := entity.NewTagRule(me, entity.TagRuleDetails{Name: &name,
		Conditions: &entity.RuleConditions{BankAccountID: &acc, Description: &cond}, Actions: &[]entity.RuleAction{{TagID: tag}}})
	_ = r.TagRules.Create(ctx, rule)
	x, _ := entity.NewTagAssignment(me, valueobject.TaggedExpense, item, tag, valueobject.TagRule, &rule.ID, nil)
	_ = r.TagAssignments.Create(ctx, []entity.TagAssignment{x})

	ids, _ := r.TagRules.DeleteByBankAccount(ctx, me, acc)
	if len(ids) != 1 || ids[0] != rule.ID {
		t.Fatalf("DeleteByBankAccount = %v", ids)
	}
	if n, _ := r.TagAssignments.DetachRules(ctx, me, ids); n != 1 {
		t.Fatalf("DetachRules = %d", n)
	}
	got, _ := r.TagAssignments.ListByItems(ctx, me, valueobject.TaggedExpense, []valueobject.ID{item})
	if len(got) != 1 || got[0].Source != valueobject.TagManual || got[0].RuleID != nil {
		t.Errorf("assignment = %+v", got)
	}
}

func TestFakeListByTags(t *testing.T) {
	r := ts.NewRepositories()
	ctx, me := ts.UserContext(t)
	_, you := ts.UserContext(t)
	a, _ := valueobject.GenerateID()
	b, _ := valueobject.GenerateID()
	add := func(user valueobject.ID, kind valueobject.TaggedKind, tag valueobject.ID) entity.TagAssignment {
		item, _ := valueobject.GenerateID()
		x, _ := entity.NewTagAssignment(user, kind, item, tag, valueobject.TagManual, nil, nil)
		if err := r.TagAssignments.Create(ctx, []entity.TagAssignment{x}); err != nil {
			t.Fatal(err)
		}
		return x
	}
	add(me, valueobject.TaggedExpense, a)
	add(me, valueobject.TaggedIncome, a)
	gone := add(me, valueobject.TaggedRecurringExpense, a)
	add(me, valueobject.TaggedIncome, b)
	add(you, valueobject.TaggedIncome, a)
	_ = r.TagAssignments.Remove(ctx, me, []valueobject.ID{gone.ID}, true)

	got, err := r.TagAssignments.ListByTags(ctx, me, []valueobject.ID{a})
	if err != nil || len(got) != 2 {
		t.Errorf("live assignments of the tag, scoped to the user: %d, %v", len(got), err)
	}
	if got, _ := r.TagAssignments.ListByTags(ctx, me, nil); len(got) != 0 {
		t.Errorf("no tags: %d", len(got))
	}
}
