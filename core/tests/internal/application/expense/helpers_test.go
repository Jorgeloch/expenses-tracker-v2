package expense_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos   *ts.Repositories
	create  expense.CreateExpense
	list    expense.ListExpenses
	get     expense.GetExpense
	delete  expense.DeleteExpense
	setTags expense.SetExpenseTags
}

func newFixture() fixture {
	r := ts.NewRepositories()
	tagger := ts.NewTagger(r)
	return fixture{
		repos:   r,
		create:  expense.CreateExpense{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		list:    expense.ListExpenses{Expenses: r.Expenses, Tagger: tagger},
		get:     expense.GetExpense{Expenses: r.Expenses, Tagger: tagger},
		delete:  expense.DeleteExpense{Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		setTags: expense.SetExpenseTags{Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
	}
}

// accountWithCard stores a Nubank-like account (closes on the 1st, due on the 9th) with a
// card for the context's user.
func (f fixture) accountWithCard(t *testing.T, ctx context.Context) (entity.BankAccount, entity.Card) {
	t.Helper()
	user, _ := actor.From(ctx)
	a, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	_ = f.repos.BankAccounts.Create(ctx, a)
	c, _ := entity.NewCard(a, "9420", "")
	_ = f.repos.Cards.Create(ctx, c)
	return a, c
}

// tag stores a tag for the context's user.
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

// rule stores an enabled rule giving the tag to descriptions containing text.
func (f fixture) rule(t *testing.T, ctx context.Context, text string, tag entity.Tag) entity.TagRule {
	t.Helper()
	user, _ := actor.From(ctx)
	cond, err := valueobject.NewDescriptionCondition("CONTAINS", text)
	if err != nil {
		t.Fatal(err)
	}
	name := "rule " + text
	r, err := entity.NewTagRule(user, entity.TagRuleDetails{
		Name: &name, Conditions: &entity.RuleConditions{Description: &cond}, Actions: &[]entity.RuleAction{{TagID: tag.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.TagRules.Create(ctx, r); err != nil {
		t.Fatal(err)
	}
	return r
}
