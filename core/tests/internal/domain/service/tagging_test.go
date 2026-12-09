package service_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

type tagFixture struct {
	t     *testing.T
	user  valueobject.ID
	tags  map[valueobject.ID]entity.Tag
	order []entity.Tag
}

func newTagFixture(t *testing.T) *tagFixture {
	user, _ := valueobject.GenerateID()
	return &tagFixture{t: t, user: user, tags: map[valueobject.ID]entity.Tag{}}
}

func (f *tagFixture) tag(name string, person bool) entity.Tag {
	f.t.Helper()
	tag, err := entity.NewTag(f.user, name, "", person)
	if err != nil {
		f.t.Fatal(err)
	}
	f.tags[tag.ID] = tag
	f.order = append(f.order, tag)
	return tag
}

func percent(t *testing.T, bps int) *valueobject.Share {
	t.Helper()
	s, err := valueobject.PercentShare(bps)
	if err != nil {
		t.Fatal(err)
	}
	return &s
}

func fixed(t *testing.T, c int64) *valueobject.Share {
	t.Helper()
	s, err := valueobject.AmountShare(cents(c))
	if err != nil {
		t.Fatal(err)
	}
	return &s
}

func (f *tagFixture) assign(kind valueobject.TaggedKind, tag entity.Tag, source valueobject.TagSource, rule *valueobject.ID, share *valueobject.Share) entity.TagAssignment {
	f.t.Helper()
	item, _ := valueobject.GenerateID()
	a, err := entity.NewTagAssignment(f.user, kind, item, tag.ID, source, rule, share)
	if err != nil {
		f.t.Fatal(err)
	}
	return a
}

func (f *tagFixture) manual(tag entity.Tag, share *valueobject.Share) entity.TagAssignment {
	return f.assign(valueobject.TaggedExpense, tag, valueobject.TagManual, nil, share)
}

func (f *tagFixture) ruleTag(tag entity.Tag, rule entity.TagRule, share *valueobject.Share) entity.TagAssignment {
	id := rule.ID
	return f.assign(valueobject.TaggedExpense, tag, valueobject.TagRule, &id, share)
}

func (f *tagFixture) rule(priority int, conditions entity.RuleConditions, actions ...entity.RuleAction) entity.TagRule {
	f.t.Helper()
	r, err := entity.NewTagRule(f.user, entity.TagRuleDetails{
		Name: ptr("rule"), Priority: &priority, Conditions: &conditions, Actions: &actions,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return r
}

func ptr[T any](v T) *T { return &v }

func contains(t *testing.T, op, value string) entity.RuleConditions {
	t.Helper()
	c, err := valueobject.NewDescriptionCondition(op, value)
	if err != nil {
		t.Fatal(err)
	}
	return entity.RuleConditions{Description: &c}
}

func isValidation(err error) bool { return errors.Is(err, domainerr.ErrValidation) }

func TestValidateAssignments(t *testing.T) {
	f := newTagFixture(t)
	normal, lu, ze := f.tag("normal", false), f.tag("Luiza", true), f.tag("Ze", true)
	expense := valueobject.TaggedExpense
	unknown, _ := valueobject.GenerateID()

	tests := []struct {
		name   string
		kind   valueobject.TaggedKind
		amount int64
		as     []entity.TagAssignment
		ok     bool
	}{
		{"no tags", expense, 1000, nil, true},
		{"unknown tag", expense, 1000, []entity.TagAssignment{{TagID: unknown}}, false},
		{"duplicate", expense, 1000, []entity.TagAssignment{f.manual(normal, nil), f.manual(normal, nil)}, false},
		{"share on non-person", expense, 1000, []entity.TagAssignment{f.manual(normal, percent(t, 5000))}, false},
		{"share on income", valueobject.TaggedIncome, 1000, []entity.TagAssignment{f.manual(lu, percent(t, 5000))}, false},
		{"person without share", expense, 1000, []entity.TagAssignment{f.manual(lu, nil)}, true},
		{"two shareless persons", expense, 1000, []entity.TagAssignment{f.manual(lu, nil), f.manual(ze, nil)}, false},
		{"percent and amount within", expense, 1000, []entity.TagAssignment{f.manual(lu, percent(t, 5000)), f.manual(ze, fixed(t, 500))}, true},
		{"percent and amount above", expense, 1000, []entity.TagAssignment{f.manual(lu, percent(t, 5000)), f.manual(ze, fixed(t, 501))}, false},
		{"amount above total", expense, 1000, []entity.TagAssignment{f.manual(lu, fixed(t, 1001))}, false},
		{"halves of 0.05", expense, 5, []entity.TagAssignment{f.manual(lu, percent(t, 5000)), f.manual(ze, percent(t, 5000))}, true},
		{"50% and 50.01%", expense, 1000, []entity.TagAssignment{f.manual(lu, percent(t, 5000)), f.manual(ze, percent(t, 5001))}, false},
		{"non-person tags don't count", expense, 1000, []entity.TagAssignment{f.manual(normal, nil), f.manual(lu, nil)}, true},
		{"recurring expense shares", valueobject.TaggedRecurringExpense, 1000, []entity.TagAssignment{f.manual(lu, percent(t, 10000))}, true},
		{"income persons without share", valueobject.TaggedIncome, 1000, []entity.TagAssignment{f.manual(lu, nil), f.manual(ze, nil)}, true},
	}
	for _, tt := range tests {
		err := service.ValidateAssignments(tt.kind, cents(tt.amount), f.tags, tt.as)
		if tt.ok && err != nil {
			t.Errorf("%s: unexpected error %v", tt.name, err)
		}
		if !tt.ok && !isValidation(err) {
			t.Errorf("%s: expected a validation error, got %v", tt.name, err)
		}
	}
}

func TestValidateAssignmentsLimit(t *testing.T) {
	f := newTagFixture(t)
	var as []entity.TagAssignment
	for i := range service.MaxItemTags + 1 {
		as = append(as, f.manual(f.tag(string(rune('a'+i)), false), nil))
	}
	if err := service.ValidateAssignments(valueobject.TaggedExpense, cents(100), f.tags, as[:service.MaxItemTags]); err != nil {
		t.Errorf("%d tags are valid: %v", service.MaxItemTags, err)
	}
	if err := service.ValidateAssignments(valueobject.TaggedExpense, cents(100), f.tags, as); !isValidation(err) {
		t.Errorf("%d tags should be refused, got %v", len(as), err)
	}
}

func TestValidateRuleActions(t *testing.T) {
	f := newTagFixture(t)
	normal, lu := f.tag("normal", false), f.tag("Luiza", true)
	unknown, _ := valueobject.GenerateID()
	ok := []entity.RuleAction{{TagID: normal.ID}, {TagID: lu.ID, Share: percent(t, 5000)}}
	if err := service.ValidateRuleActions(ok, f.tags); err != nil {
		t.Errorf("unexpected error %v", err)
	}
	if err := service.ValidateRuleActions([]entity.RuleAction{{TagID: unknown}}, f.tags); !isValidation(err) {
		t.Errorf("unknown tag should be refused, got %v", err)
	}
	if err := service.ValidateRuleActions([]entity.RuleAction{{TagID: normal.ID, Share: percent(t, 5000)}}, f.tags); !isValidation(err) {
		t.Errorf("a share on a non-person tag should be refused, got %v", err)
	}
}

func TestEvaluateRules(t *testing.T) {
	f := newTagFixture(t)
	a, b, c := f.tag("a", false), f.tag("b", false), f.tag("Luiza", true)
	subject := entity.RuleSubject{Kind: valueobject.TaggedExpense, Description: "DL *UberRides"}

	t.Run("matching ignores accents, case and spaces", func(t *testing.T) {
		r := f.rule(0, contains(t, "CONTAINS", "ÜBER rides"), entity.RuleAction{TagID: a.ID})
		got := service.EvaluateRules(subject, []entity.TagRule{r})
		if len(got) != 1 || got[0].TagID != a.ID || got[0].RuleID != r.ID {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("card and description are AND-ed", func(t *testing.T) {
		acc, card := f.user, f.user
		cond := contains(t, "CONTAINS", "uber")
		cond.BankAccountID, cond.CardID = &acc, &card
		r := f.rule(0, cond, entity.RuleAction{TagID: a.ID})
		s := subject
		s.BankAccountID, s.CardID = &acc, &card
		if got := service.EvaluateRules(s, []entity.TagRule{r}); len(got) != 1 {
			t.Errorf("all conditions hold: %+v", got)
		}
		if got := service.EvaluateRules(subject, []entity.TagRule{r}); len(got) != 0 {
			t.Errorf("card missing: %+v", got)
		}
	})
	t.Run("priority wins on the same tag", func(t *testing.T) {
		low := f.rule(5, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: c.ID, Share: percent(t, 2000)})
		high := f.rule(1, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: c.ID, Share: percent(t, 5000)})
		got := service.EvaluateRules(subject, []entity.TagRule{low, high})
		if len(got) != 1 || got[0].RuleID != high.ID || got[0].Share.Bps != 5000 {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("a tie goes to the older rule", func(t *testing.T) {
		older := f.rule(0, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: a.ID})
		newer := f.rule(0, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: a.ID})
		got := service.EvaluateRules(subject, []entity.TagRule{newer, older})
		if len(got) != 1 || got[0].RuleID != older.ID {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("applies to, disabled", func(t *testing.T) {
		onIncome := f.rule(0, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: a.ID})
		if err := onIncome.Change(entity.TagRuleDetails{AppliesTo: ptr(valueobject.RuleOnIncome)}); err != nil {
			t.Fatal(err)
		}
		disabled := f.rule(0, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: b.ID})
		disabled.Enabled = false
		if got := service.EvaluateRules(subject, []entity.TagRule{onIncome, disabled}); len(got) != 0 {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("incomes get no shares", func(t *testing.T) {
		r := f.rule(0, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: c.ID, Share: percent(t, 5000)})
		s := subject
		s.Kind = valueobject.TaggedIncome
		got := service.EvaluateRules(s, []entity.TagRule{r})
		if len(got) != 1 || got[0].Share != nil {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("result follows rule order", func(t *testing.T) {
		second := f.rule(2, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: b.ID})
		first := f.rule(1, contains(t, "CONTAINS", "uber"), entity.RuleAction{TagID: a.ID}, entity.RuleAction{TagID: c.ID})
		got := service.EvaluateRules(subject, []entity.TagRule{second, first})
		if len(got) != 3 || got[0].TagID != a.ID || got[1].TagID != c.ID || got[2].TagID != b.ID {
			t.Errorf("got %+v", got)
		}
	})
}

func TestReconcileRuleTags(t *testing.T) {
	f := newTagFixture(t)
	normal, lu, ze := f.tag("normal", false), f.tag("Luiza", true), f.tag("Ze", true)
	persons := map[valueobject.ID]bool{lu.ID: true, ze.ID: true}
	r1 := f.rule(1, contains(t, "CONTAINS", "x"), entity.RuleAction{TagID: normal.ID})
	r2 := f.rule(2, contains(t, "CONTAINS", "x"), entity.RuleAction{TagID: normal.ID})
	amount := cents(1000)
	want := func(tag entity.Tag, rule entity.TagRule, share *valueobject.Share) service.RuleTag {
		return service.RuleTag{TagID: tag.ID, RuleID: rule.ID, Share: share}
	}
	in := func(current []entity.TagAssignment, wanted []service.RuleTag) service.RuleTagsInput {
		return service.RuleTagsInput{Amount: &amount, Persons: persons, Current: current, Wanted: wanted, Dismissed: map[valueobject.ID]bool{}}
	}

	t.Run("adds missing", func(t *testing.T) {
		got := service.ReconcileRuleTags(in(nil, []service.RuleTag{want(normal, r1, nil)}))
		if len(got.Add) != 1 || len(got.Update) != 0 || len(got.Remove) != 0 {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("nothing to do", func(t *testing.T) {
		cur := f.ruleTag(normal, r1, nil)
		if got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, []service.RuleTag{want(normal, r1, nil)})); !got.IsEmpty() {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("updates a changed share", func(t *testing.T) {
		cur := f.ruleTag(lu, r1, percent(t, 5000))
		got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, []service.RuleTag{want(lu, r1, percent(t, 3000))}))
		if len(got.Update) != 1 || got.Update[0].ID != cur.ID || got.Update[0].Share.Bps != 3000 {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("updates a changed rule", func(t *testing.T) {
		cur := f.ruleTag(normal, r1, nil)
		got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, []service.RuleTag{want(normal, r2, nil)}))
		if len(got.Update) != 1 || *got.Update[0].RuleID != r2.ID {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("removes rule tags no rule gives", func(t *testing.T) {
		cur := f.ruleTag(normal, r1, nil)
		got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, nil))
		if len(got.Remove) != 1 || got.Remove[0].ID != cur.ID {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("never touches manual tags", func(t *testing.T) {
		cur := f.manual(normal, nil)
		if got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, nil)); !got.IsEmpty() {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("manual wins over a wanted rule tag", func(t *testing.T) {
		cur := f.manual(lu, percent(t, 2000))
		if got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, []service.RuleTag{want(lu, r1, percent(t, 5000))})); !got.IsEmpty() {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("stops adding at the tag limit", func(t *testing.T) {
		var current []entity.TagAssignment
		for i := 0; i < service.MaxItemTags-1; i++ {
			current = append(current, f.manual(f.tag(fmt.Sprintf("m%d", i), false), nil))
		}
		extra1, extra2 := f.tag("e1", false), f.tag("e2", false)
		got := service.ReconcileRuleTags(in(current, []service.RuleTag{want(extra1, r1, nil), want(extra2, r1, nil)}))
		if len(got.Add) != 1 || got.Add[0].TagID != extra1.ID {
			t.Errorf("19 manual + 2 wanted must add only the first, got %+v", got)
		}
	})
	t.Run("a tag the rules already gave counts toward the limit", func(t *testing.T) {
		var current []entity.TagAssignment
		for i := 0; i < service.MaxItemTags-1; i++ {
			current = append(current, f.manual(f.tag(fmt.Sprintf("m%d", i), false), nil))
		}
		kept, added := f.tag("kept", false), f.tag("added", false)
		current = append(current, f.ruleTag(kept, r1, nil))
		got := service.ReconcileRuleTags(in(current, []service.RuleTag{want(added, r1, nil), want(kept, r1, nil)}))
		if len(got.Add) != 0 || len(got.Remove) != 0 {
			t.Errorf("the item is full, got %+v", got)
		}
	})
	t.Run("dismissed isn't added back", func(t *testing.T) {
		input := in(nil, []service.RuleTag{want(normal, r1, nil)})
		input.Dismissed[normal.ID] = true
		if got := service.ReconcileRuleTags(input); !got.IsEmpty() {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("overflow is skipped, higher priority kept", func(t *testing.T) {
		got := service.ReconcileRuleTags(in(nil, []service.RuleTag{want(lu, r1, percent(t, 6000)), want(ze, r2, percent(t, 5000))}))
		if len(got.Add) != 1 || got.Add[0].TagID != lu.ID {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("manual shares count first", func(t *testing.T) {
		cur := f.manual(ze, percent(t, 5000))
		got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur}, []service.RuleTag{want(lu, r1, percent(t, 6000)), want(normal, r1, nil)}))
		if len(got.Add) != 1 || got.Add[0].TagID != normal.ID {
			t.Errorf("the person tag should be skipped but not the normal one: %+v", got)
		}
	})
	t.Run("skipped tag already on the item is removed", func(t *testing.T) {
		cur := f.ruleTag(lu, r1, percent(t, 6000))
		manualZe := f.manual(ze, percent(t, 5000))
		got := service.ReconcileRuleTags(in([]entity.TagAssignment{cur, manualZe}, []service.RuleTag{want(lu, r1, percent(t, 6000))}))
		if len(got.Remove) != 1 || got.Remove[0].ID != cur.ID {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("incomes never skip", func(t *testing.T) {
		input := in(nil, []service.RuleTag{want(lu, r1, nil), want(ze, r2, nil)})
		input.Amount = nil
		if got := service.ReconcileRuleTags(input); len(got.Add) != 2 {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("exact arithmetic", func(t *testing.T) {
		tiny := cents(5)
		input := in(nil, []service.RuleTag{want(lu, r1, percent(t, 5000)), want(ze, r2, percent(t, 5000))})
		input.Amount = &tiny
		if got := service.ReconcileRuleTags(input); len(got.Add) != 2 {
			t.Errorf("50%% + 50%% of 0.05 fit: %+v", got)
		}
		input = in(nil, []service.RuleTag{want(lu, r1, percent(t, 5000)), want(ze, r2, percent(t, 5001))})
		if got := service.ReconcileRuleTags(input); len(got.Add) != 1 {
			t.Errorf("50%% + 50.01%% don't fit: %+v", got)
		}
	})
}
