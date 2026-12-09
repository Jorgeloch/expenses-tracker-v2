package card_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteCardFreesItsDigits(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a := f.account(t, ctx)
	c := f.mustCreate(t, ctx, a.ID.String(), "9420")

	if err := f.delete.Execute(ctx, c.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := f.delete.Execute(ctx, c.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleting twice = %v, want not found", err)
	}
	f.mustCreate(t, ctx, a.ID.String(), "9420")
}

func TestDeleteCardDeletesItsTagRulesAndKeepsTheirTagsAsManual(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	a := f.account(t, ctx)
	c := f.mustCreate(t, ctx, a.ID.String(), "9420")
	other := f.mustCreate(t, ctx, a.ID.String(), "2265")
	cardID, otherID := ts.MustID(t, c.ID), ts.MustID(t, other.ID)

	tag, _ := entity.NewTag(user, "t", "", false)
	_ = f.repos.Tags.Create(ctx, tag)
	cond, _ := valueobject.NewDescriptionCondition("CONTAINS", "x")
	mk := func(name string, id valueobject.ID) entity.TagRule {
		conditions := entity.RuleConditions{BankAccountID: &a.ID, CardID: &id, Description: &cond}
		r, err := entity.NewTagRule(user, entity.TagRuleDetails{Name: &name, Conditions: &conditions, Actions: &[]entity.RuleAction{{TagID: tag.ID}}})
		if err != nil {
			t.Fatal(err)
		}
		_ = f.repos.TagRules.Create(ctx, r)
		return r
	}
	onCard, onOther := mk("on the card", cardID), mk("on the other card", otherID)
	item, _ := valueobject.GenerateID()
	ruleID := onCard.ID
	given, _ := entity.NewTagAssignment(user, valueobject.TaggedExpense, item, tag.ID, valueobject.TagRule, &ruleID, nil)
	_ = f.repos.TagAssignments.Create(ctx, []entity.TagAssignment{given})

	if err := f.delete.Execute(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repos.TagRules.FindByID(ctx, user, onCard.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("the rule on the deleted card must be deleted: %v", err)
	}
	if _, err := f.repos.TagRules.FindByID(ctx, user, onOther.ID); err != nil {
		t.Errorf("the rule on another card must stay: %v", err)
	}
	got, _ := f.repos.TagAssignments.ListByItems(ctx, user, valueobject.TaggedExpense, []valueobject.ID{item})
	if len(got) != 1 || got[0].Source != valueobject.TagManual || got[0].RuleID != nil {
		t.Errorf("the tags of a deleted rule must become MANUAL, got %+v", got)
	}
}
