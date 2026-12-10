package tagrule_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	tagger tagging.Tagger
	create tagrule.CreateTagRule
	list   tagrule.ListTagRules
	get    tagrule.GetTagRule
	update tagrule.UpdateTagRule
	delete tagrule.DeleteTagRule
	apply  tagrule.ApplyTagRules
}

func newFixture() fixture {
	r := ts.NewRepositories()
	tagger := ts.NewTagger(r)
	return fixture{
		repos:  r,
		tagger: tagger,
		create: tagrule.CreateTagRule{Accounts: r.BankAccounts, Cards: r.Cards, Tags: r.Tags, Rules: r.TagRules},
		list:   tagrule.ListTagRules{Rules: r.TagRules},
		get:    tagrule.GetTagRule{Rules: r.TagRules},
		update: tagrule.UpdateTagRule{Accounts: r.BankAccounts, Cards: r.Cards, Tags: r.Tags, Rules: r.TagRules, Tx: r.Tx},
		delete: tagrule.DeleteTagRule{Rules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
		apply: tagrule.ApplyTagRules{
			Expenses: r.Expenses, Incomes: r.Incomes, RecurringExpenses: r.RecurringExpenses,
			Rules: r.TagRules, Tagger: tagger, Tx: r.Tx,
		},
	}
}

func (f fixture) tag(t *testing.T, ctx context.Context, name string, person bool) entity.Tag {
	t.Helper()
	user, _ := actor.From(ctx)
	tag, err := entity.NewTag(user, name, "", person)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.Tags.Create(ctx, tag); err != nil {
		t.Fatal(err)
	}
	return tag
}

func (f fixture) accountWithCard(t *testing.T, ctx context.Context) (entity.BankAccount, entity.Card) {
	t.Helper()
	user, _ := actor.From(ctx)
	a, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	_ = f.repos.BankAccounts.Create(ctx, a)
	c, _ := entity.NewCard(a, "9420", "")
	_ = f.repos.Cards.Create(ctx, c)
	return a, c
}

func contains(text string) *dto.DescriptionConditionDTO {
	return &dto.DescriptionConditionDTO{Op: "CONTAINS", Value: text}
}

func ref(tag entity.Tag, share *appdto.ShareDTO) appdto.TagRefDTO {
	return appdto.TagRefDTO{TagID: tag.ID.String(), Share: share}
}

func percent(p string) *appdto.ShareDTO { return &appdto.ShareDTO{Percent: &p} }

// mustCreate creates a rule matching descriptions with text, giving the tags.
func (f fixture) mustCreate(t *testing.T, ctx context.Context, name, text string, tags ...entity.Tag) dto.TagRuleDTO {
	t.Helper()
	var actions []appdto.TagRefDTO
	for _, tg := range tags {
		actions = append(actions, ref(tg, nil))
	}
	got, err := f.create.Execute(ctx, dto.CreateTagRuleRequestDTO{
		Name: name, Conditions: &dto.RuleConditionsDTO{Description: contains(text)}, Actions: actions,
	})
	if err != nil {
		t.Fatalf("create rule: %v", err)
	}
	return got
}

// expense stores a cash expense and returns its ID.
func (f fixture) expense(t *testing.T, ctx context.Context, description string, date string) valueobject.ID {
	t.Helper()
	user, _ := actor.From(ctx)
	e, err := entity.NewCashExpense(user, entity.ExpenseDetails{Description: description, Amount: valueobject.NewMoney(1000), Date: ts.MustDate(t, date)})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.Expenses.Create(ctx, e, nil); err != nil {
		t.Fatal(err)
	}
	return e.ID
}

func (f fixture) tagsOf(t *testing.T, ctx context.Context, kind valueobject.TaggedKind, id valueobject.ID) []string {
	t.Helper()
	user, _ := actor.From(ctx)
	got, err := f.tagger.LoadOne(ctx, user, kind, id)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, g := range got {
		out = append(out, g.Name+":"+g.Source)
	}
	return out
}

func isValidation(err error) bool { return errors.Is(err, domainerr.ErrValidation) }
func isNotFound(err error) bool   { return errors.Is(err, domainerr.ErrNotFound) }
