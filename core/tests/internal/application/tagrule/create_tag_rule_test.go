package tagrule_test

import (
	"context"
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateTagRuleDefaults(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	lu := f.tag(t, ctx, "Luiza", true)

	got, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
		Name:       "  Uber ",
		Conditions: &dto.RuleConditionsDTO{Description: &dto.DescriptionConditionDTO{Op: "CONTAINS", Value: "  DL *Uber "}},
		Actions:    []appdto.TagRefDTO{ref(lu, percent("50"))},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == "" || got.Name != "Uber" || !got.Enabled || got.AppliesTo != "ANY" || got.Priority != 0 {
		t.Errorf("defaults = %+v", got)
	}
	if d := got.Conditions.Description; d == nil || d.Op != "CONTAINS" || d.Value != "DL *Uber" {
		t.Errorf("the description must be trimmed: %+v", got.Conditions)
	}
	if len(got.Actions) != 1 || got.Actions[0].TagID != lu.ID.String() || *got.Actions[0].Share.Percent != "50.00" {
		t.Errorf("actions = %+v", got.Actions)
	}
}

func TestCreateTagRuleWithEveryField(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	tag := f.tag(t, ctx, "a", false)
	acc, _ := f.accountWithCard(t, ctx)
	got, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
		Name: "r", Priority: ts.Ptr(3), Enabled: ts.Ptr(false), AppliesTo: "EXPENSE",
		Conditions: &dto.RuleConditionsDTO{BankAccountID: ts.Ptr(acc.ID.String())},
		Actions:    []appdto.TagRefDTO{ref(tag, nil)},
	})
	if err != nil || got.Priority != 3 || got.Enabled || got.AppliesTo != "EXPENSE" || *got.Conditions.BankAccountID != acc.ID.String() {
		t.Errorf("rule = %+v, %v", got, err)
	}
}

func TestCreateTagRuleCardImpliesItsAccount(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	tag := f.tag(t, ctx, "a", false)
	acc, card := f.accountWithCard(t, ctx)
	other, _ := f.accountWithCard(t, ctx)
	actions := []appdto.TagRefDTO{ref(tag, nil)}

	got, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
		Name: "r", Conditions: &dto.RuleConditionsDTO{CardID: ts.Ptr(card.ID.String())}, Actions: actions,
	})
	if err != nil || got.Conditions.BankAccountID == nil || *got.Conditions.BankAccountID != acc.ID.String() {
		t.Errorf("cardId alone should fill the account: %+v, %v", got.Conditions, err)
	}
	if _, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
		Name: "r", Conditions: &dto.RuleConditionsDTO{CardID: ts.Ptr(card.ID.String()), BankAccountID: ts.Ptr(acc.ID.String())}, Actions: actions,
	}); err != nil {
		t.Errorf("a card with its own account: %v", err)
	}
	if _, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
		Name: "r", Conditions: &dto.RuleConditionsDTO{CardID: ts.Ptr(card.ID.String()), BankAccountID: ts.Ptr(other.ID.String())}, Actions: actions,
	}); !isValidation(err) {
		t.Errorf("a card of another account = %v, want validation error", err)
	}
}

func TestCreateTagRuleValidation(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	theirs, _ := ts.UserContext(t)
	plain, person := f.tag(t, ctx, "plain", false), f.tag(t, ctx, "Luiza", true)
	theirTag := f.tag(t, theirs, "theirs", false)
	theirAcc, theirCard := f.accountWithCard(t, theirs)
	desc := &dto.RuleConditionsDTO{Description: contains("x")}
	ok := []appdto.TagRefDTO{ref(plain, nil)}

	tests := map[string]dto.CreateTagRuleRequestDTO{
		"no name":              {Conditions: desc, Actions: ok},
		"no conditions":        {Name: "r", Actions: ok},
		"empty conditions":     {Name: "r", Conditions: &dto.RuleConditionsDTO{}, Actions: ok},
		"no actions":           {Name: "r", Conditions: desc},
		"bad appliesTo":        {Name: "r", Conditions: desc, Actions: ok, AppliesTo: "BOTH"},
		"negative priority":    {Name: "r", Conditions: desc, Actions: ok, Priority: ts.Ptr(-1)},
		"bad description op":   {Name: "r", Conditions: &dto.RuleConditionsDTO{Description: &dto.DescriptionConditionDTO{Op: "LIKE", Value: "x"}}, Actions: ok},
		"another user's tag":   {Name: "r", Conditions: desc, Actions: []appdto.TagRefDTO{ref(theirTag, nil)}},
		"malformed tag":        {Name: "r", Conditions: desc, Actions: []appdto.TagRefDTO{{TagID: "x"}}},
		"share on normal tag":  {Name: "r", Conditions: desc, Actions: []appdto.TagRefDTO{ref(plain, percent("10"))}},
		"bad share":            {Name: "r", Conditions: desc, Actions: []appdto.TagRefDTO{ref(person, percent("0"))}},
		"duplicate tag":        {Name: "r", Conditions: desc, Actions: []appdto.TagRefDTO{ref(plain, nil), ref(plain, nil)}},
		"another user's acct":  {Name: "r", Conditions: &dto.RuleConditionsDTO{BankAccountID: ts.Ptr(theirAcc.ID.String())}, Actions: ok},
		"another user's card":  {Name: "r", Conditions: &dto.RuleConditionsDTO{CardID: ts.Ptr(theirCard.ID.String())}, Actions: ok},
		"malformed account ID": {Name: "r", Conditions: &dto.RuleConditionsDTO{BankAccountID: ts.Ptr("x")}, Actions: ok},
	}
	for name, in := range tests {
		if _, err := f.create.Execute(ctx, in); !isValidation(err) {
			t.Errorf("%s: expected a validation error, got %v", name, err)
		}
	}
}

func TestCreateTagRuleNeedsAnActor(t *testing.T) {
	f := newFixture()
	if _, err := f.create.Execute(context.Background(), dto.CreateTagRuleRequestDTO{Name: "r"}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("without an actor = %v", err)
	}
}
