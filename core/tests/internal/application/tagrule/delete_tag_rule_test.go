package tagrule_test

import (
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestDeleteTagRule(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	lu := f.tag(t, ctx, "Luiza", true)
	rule := f.mustCreate(t, ctx, "r", "uber", lu)
	keep := f.mustCreate(t, ctx, "keep", "ifood", f.tag(t, ctx, "b", false))

	if err := f.delete.Execute(other, rule.ID); !isNotFound(err) {
		t.Errorf("another user's rule = %v", err)
	}
	if err := f.delete.Execute(ctx, "nope"); !isNotFound(err) {
		t.Errorf("malformed ID = %v", err)
	}
	if err := f.delete.Execute(ctx, rule.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.get.Execute(ctx, rule.ID); !isNotFound(err) {
		t.Errorf("the rule is still there: %v", err)
	}
	if _, err := f.get.Execute(ctx, keep.ID); err != nil {
		t.Errorf("another rule was deleted: %v", err)
	}
}

func TestDeleteTagRuleTurnsItsTagsManual(t *testing.T) {
	f := newFixture()
	ctx, user := ts.UserContext(t)
	lu := f.tag(t, ctx, "Luiza", true)
	rule := f.mustCreate(t, ctx, "r", "uber", lu)
	// The rule gives Luiza 50%.
	half := percent("50")
	if _, err := f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{ID: rule.ID, Actions: &[]appdto.TagRefDTO{ref(lu, half)}}); err != nil {
		t.Fatal(err)
	}
	id := f.expense(t, ctx, "uber", "2026-01-01")
	if _, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{}); err != nil {
		t.Fatal(err)
	}
	if got := f.tagsOf(t, ctx, valueobject.TaggedExpense, id); len(got) != 1 || got[0] != "Luiza:RULE" {
		t.Fatalf("before = %v", got)
	}

	if err := f.delete.Execute(ctx, rule.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := f.tagger.LoadOne(ctx, user, valueobject.TaggedExpense, id)
	if len(got) != 1 || got[0].Source != "MANUAL" || got[0].RuleID != nil || got[0].Share == nil || *got[0].Share.Percent != "50.00" {
		t.Errorf("after = %+v, want MANUAL with the share kept", got)
	}
	// A later apply leaves it alone.
	counts, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{})
	if err != nil || counts.Removed != 0 || counts.Added != 0 {
		t.Errorf("apply after delete = %+v, %v", counts, err)
	}
}
