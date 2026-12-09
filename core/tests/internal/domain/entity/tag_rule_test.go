package entity_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func descr(t *testing.T, op, v string) *valueobject.DescriptionCondition {
	t.Helper()
	c, err := valueobject.NewDescriptionCondition(op, v)
	if err != nil {
		t.Fatal(err)
	}
	return &c
}

func ptr[T any](v T) *T { return &v }

func ruleDetails(t *testing.T) entity.TagRuleDetails {
	t.Helper()
	return entity.TagRuleDetails{
		Name:       ptr("Uber"),
		Conditions: &entity.RuleConditions{Description: descr(t, "CONTAINS", "uber")},
		Actions:    &[]entity.RuleAction{{TagID: newID(t)}},
	}
}

func newRule(t *testing.T, mutate func(*entity.TagRuleDetails)) (entity.TagRule, error) {
	t.Helper()
	d := ruleDetails(t)
	if mutate != nil {
		mutate(&d)
	}
	return entity.NewTagRule(newID(t), d)
}

func TestNewTagRule(t *testing.T) {
	r, err := newRule(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Enabled || r.AppliesTo != valueobject.RuleOnAny || r.Priority != 0 || r.ID.IsZero() || len(r.Actions) != 1 {
		t.Errorf("unexpected defaults %+v", r)
	}
}

func TestNewTagRuleValidation(t *testing.T) {
	acc, card := newID(t), newID(t)
	tests := map[string]func(*entity.TagRuleDetails){
		"no name":         func(d *entity.TagRuleDetails) { d.Name = ptr(" ") },
		"101 runes":       func(d *entity.TagRuleDetails) { d.Name = ptr(strings.Repeat("é", 101)) },
		"negative prio":   func(d *entity.TagRuleDetails) { d.Priority = ptr(-1) },
		"no condition":    func(d *entity.TagRuleDetails) { d.Conditions = &entity.RuleConditions{} },
		"card no account": func(d *entity.TagRuleDetails) { d.Conditions = &entity.RuleConditions{CardID: &card} },
		"enabled no acts": func(d *entity.TagRuleDetails) { d.Actions = &[]entity.RuleAction{} },
		"21 actions": func(d *entity.TagRuleDetails) {
			var as []entity.RuleAction
			for range 21 {
				as = append(as, entity.RuleAction{TagID: newID(t)})
			}
			d.Actions = &as
		},
		"duplicate tag": func(d *entity.TagRuleDetails) {
			id := newID(t)
			d.Actions = &[]entity.RuleAction{{TagID: id}, {TagID: id}}
		},
		"empty target": func(d *entity.TagRuleDetails) { d.AppliesTo = ptr(valueobject.RuleTarget("")) },
		"bad target":   func(d *entity.TagRuleDetails) { d.AppliesTo = ptr(valueobject.RuleTarget("X")) },
	}
	_ = acc
	for name, mutate := range tests {
		if _, err := newRule(t, mutate); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s should be a validation error, got %v", name, err)
		}
	}
	if _, err := newRule(t, func(d *entity.TagRuleDetails) {
		d.Enabled, d.Actions = ptr(false), &[]entity.RuleAction{}
	}); err != nil {
		t.Errorf("a disabled rule with no actions is valid: %v", err)
	}
	if _, err := newRule(t, func(d *entity.TagRuleDetails) {
		d.Conditions = &entity.RuleConditions{BankAccountID: &acc, CardID: &card}
	}); err != nil {
		t.Errorf("a card with its account is valid: %v", err)
	}
	var twenty []entity.RuleAction
	for range 20 {
		twenty = append(twenty, entity.RuleAction{TagID: newID(t)})
	}
	if _, err := newRule(t, func(d *entity.TagRuleDetails) { d.Actions = &twenty }); err != nil {
		t.Errorf("20 actions are valid: %v", err)
	}
}

func TestTagRuleChange(t *testing.T) {
	r, err := newRule(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Change(entity.TagRuleDetails{Name: ptr("New"), Priority: ptr(3), AppliesTo: ptr(valueobject.RuleOnIncome)}); err != nil {
		t.Fatal(err)
	}
	if r.Name != "New" || r.Priority != 3 || r.AppliesTo != valueobject.RuleOnIncome || len(r.Actions) != 1 {
		t.Errorf("unexpected rule %+v", r)
	}
	// An invalid change leaves everything as it was, including fields that were valid.
	before := r
	err = r.Change(entity.TagRuleDetails{Name: ptr("Other"), AppliesTo: ptr(valueobject.RuleTarget(""))})
	if !errors.Is(err, domainerr.ErrValidation) {
		t.Fatalf("an empty appliesTo must be refused, got %v", err)
	}
	if r.Name != before.Name || r.AppliesTo != before.AppliesTo {
		t.Errorf("an invalid change must be atomic: %+v", r)
	}
}

func TestTagRuleRemoveTag(t *testing.T) {
	a, b := newID(t), newID(t)
	r, err := newRule(t, func(d *entity.TagRuleDetails) { d.Actions = &[]entity.RuleAction{{TagID: a}, {TagID: b}} })
	if err != nil {
		t.Fatal(err)
	}
	r.RemoveTag(a)
	if len(r.Actions) != 1 || r.Actions[0].TagID != b || !r.Enabled {
		t.Errorf("only the action for a should go, rule stays enabled: %+v", r)
	}
	r.RemoveTag(b)
	if len(r.Actions) != 0 || r.Enabled {
		t.Errorf("a rule left with no actions is disabled: %+v", r)
	}
}

func TestTagRuleMatches(t *testing.T) {
	acc, other, card := newID(t), newID(t), newID(t)
	build := func(c entity.RuleConditions, mutate func(*entity.TagRuleDetails)) entity.TagRule {
		r, err := newRule(t, func(d *entity.TagRuleDetails) {
			d.Conditions = &c
			if mutate != nil {
				mutate(d)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	subject := entity.RuleSubject{Kind: valueobject.TaggedExpense, BankAccountID: &acc, CardID: &card, Description: "DL *UberRides"}
	all := build(entity.RuleConditions{BankAccountID: &acc, CardID: &card, Description: descr(t, "CONTAINS", "uber")}, nil)

	tests := []struct {
		name string
		rule entity.TagRule
		s    entity.RuleSubject
		want bool
	}{
		{"all hold", all, subject, true},
		{"disabled", build(entity.RuleConditions{BankAccountID: &acc}, func(d *entity.TagRuleDetails) {
			d.Enabled, d.Actions = ptr(false), &[]entity.RuleAction{}
		}), subject, false},
		{"other kind", build(entity.RuleConditions{BankAccountID: &acc}, func(d *entity.TagRuleDetails) { d.AppliesTo = ptr(valueobject.RuleOnIncome) }), subject, false},
		{"same kind", build(entity.RuleConditions{BankAccountID: &acc}, func(d *entity.TagRuleDetails) { d.AppliesTo = ptr(valueobject.RuleOnExpense) }), subject, true},
		{"account mismatch", build(entity.RuleConditions{BankAccountID: &other}, nil), subject, false},
		{"account missing", build(entity.RuleConditions{BankAccountID: &acc}, nil), entity.RuleSubject{Kind: valueobject.TaggedExpense, Description: "x"}, false},
		{"card mismatch", build(entity.RuleConditions{BankAccountID: &acc, CardID: &other}, nil), subject, false},
		{"card missing", build(entity.RuleConditions{BankAccountID: &acc, CardID: &card}, nil), entity.RuleSubject{Kind: valueobject.TaggedExpense, BankAccountID: &acc}, false},
		{"description mismatch", build(entity.RuleConditions{Description: descr(t, "CONTAINS", "ifood")}, nil), subject, false},
		{"description only", build(entity.RuleConditions{Description: descr(t, "CONTAINS", "uber")}, nil), entity.RuleSubject{Kind: valueobject.TaggedIncome, Description: "uber"}, true},
	}
	for _, tt := range tests {
		if got := tt.rule.Matches(tt.s); got != tt.want {
			t.Errorf("%s: Matches = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestTagRuleBefore(t *testing.T) {
	older, _ := newRule(t, nil)
	newer, _ := newRule(t, nil)
	if !older.Before(newer) || newer.Before(older) {
		t.Error("with equal priority the older rule goes first")
	}
	older.Priority = 5
	newer.Priority = 1
	if !newer.Before(older) || older.Before(newer) {
		t.Error("the lower priority goes first")
	}
}
