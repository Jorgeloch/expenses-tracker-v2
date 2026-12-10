package tagrule_test

import (
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUpdateTagRulePartial(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	a, b := f.tag(t, ctx, "a", false), f.tag(t, ctx, "b", false)
	rule := f.mustCreate(t, ctx, "r", "uber", a)

	got, err := f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{ID: rule.ID, Name: ts.Ptr("renamed"), Priority: ts.Ptr(7)})
	if err != nil || got.Name != "renamed" || got.Priority != 7 || len(got.Actions) != 1 || got.Conditions.Description == nil {
		t.Fatalf("update = %+v, %v (omitted fields must be kept)", got, err)
	}

	// Conditions and actions replace the whole value.
	got, err = f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{
		ID:         rule.ID,
		Conditions: &dto.RuleConditionsDTO{Description: &dto.DescriptionConditionDTO{Op: "EQUALS", Value: "ifood"}},
		Actions:    &[]appdto.TagRefDTO{ref(b, nil)},
		AppliesTo:  ts.Ptr("INCOME"),
		Enabled:    ts.Ptr(true),
	})
	if err != nil || got.Conditions.Description.Op != "EQUALS" || len(got.Actions) != 1 || got.Actions[0].TagID != b.ID.String() || got.AppliesTo != "INCOME" {
		t.Errorf("replace = %+v, %v", got, err)
	}
	stored, _ := f.get.Execute(ctx, rule.ID)
	if stored.Actions[0].TagID != b.ID.String() {
		t.Errorf("the change wasn't saved: %+v", stored)
	}
}

func TestUpdateTagRuleValidation(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	plain := f.tag(t, ctx, "a", false)
	rule := f.mustCreate(t, ctx, "r", "uber", plain)
	theirTag := f.tag(t, other, "t", false)

	tests := map[string]dto.UpdateTagRuleRequestDTO{
		"blank name":          {ID: rule.ID, Name: ts.Ptr(" ")},
		"bad appliesTo":       {ID: rule.ID, AppliesTo: ts.Ptr("")},
		"negative priority":   {ID: rule.ID, Priority: ts.Ptr(-1)},
		"empty conditions":    {ID: rule.ID, Conditions: &dto.RuleConditionsDTO{}},
		"no actions enabled":  {ID: rule.ID, Actions: &[]appdto.TagRefDTO{}},
		"share on normal tag": {ID: rule.ID, Actions: &[]appdto.TagRefDTO{ref(plain, percent("5"))}},
		"another user's tag":  {ID: rule.ID, Actions: &[]appdto.TagRefDTO{ref(theirTag, nil)}},
	}
	for name, in := range tests {
		if _, err := f.update.Execute(ctx, in); !isValidation(err) {
			t.Errorf("%s: expected a validation error, got %v", name, err)
		}
	}
	// A failed update changes nothing.
	if got, _ := f.get.Execute(ctx, rule.ID); got.Name != "r" || len(got.Actions) != 1 {
		t.Errorf("rule changed: %+v", got)
	}
	if _, err := f.update.Execute(other, dto.UpdateTagRuleRequestDTO{ID: rule.ID, Name: ts.Ptr("x")}); !isNotFound(err) {
		t.Errorf("another user's rule = %v", err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{ID: "nope"}); !isNotFound(err) {
		t.Errorf("malformed ID = %v", err)
	}
}

func TestUpdateTagRuleDisableKeepsItsTags(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	tag := f.tag(t, ctx, "a", false)
	rule := f.mustCreate(t, ctx, "r", "uber", tag)
	id := f.expense(t, ctx, "uber", "2026-01-01")
	if _, err := f.apply.Execute(ctx, dto.ApplyTagRulesRequestDTO{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.update.Execute(ctx, dto.UpdateTagRuleRequestDTO{ID: rule.ID, Enabled: ts.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if got := f.tagsOf(t, ctx, "EXPENSE", id); len(got) != 1 {
		t.Errorf("disabling converts nothing, got %v", got)
	}
}
