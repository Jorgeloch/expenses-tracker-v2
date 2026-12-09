package income_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos   *ts.Repositories
	create  income.CreateIncome
	list    income.ListIncomes
	get     income.GetIncome
	series  income.GetIncomeSeries
	update  income.UpdateIncome
	stop    income.StopIncome
	delete  income.DeleteIncome
	set     income.SetIncomeOccurrence
	clear   income.ClearIncomeOccurrence
	setTags income.SetIncomeTags
}

// newFixture wires the use cases with "today" fixed on 2026-12-08.
func newFixture() fixture {
	r := ts.NewRepositories()
	tagger := ts.NewTagger(r)
	return fixture{
		repos:   r,
		create:  income.CreateIncome{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		list:    income.ListIncomes{Incomes: r.Incomes, Overrides: r.Overrides, Tagger: tagger},
		get:     income.GetIncome{Incomes: r.Incomes, Tagger: tagger},
		series:  income.GetIncomeSeries{Incomes: r.Incomes, Tagger: tagger},
		update:  income.UpdateIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tagger: tagger, Tx: r.Tx, Clock: ts.FixedClock(2026, 12, 8)},
		stop:    income.StopIncome{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		delete:  income.DeleteIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tagger: tagger, Tx: r.Tx},
		setTags: income.SetIncomeTags{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		set:     income.SetIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},
		clear:   income.ClearIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},
	}
}

func rule(frequency string, start string) *appdto.RecurrenceDTO {
	return &appdto.RecurrenceDTO{Frequency: frequency, Interval: 1, Start: start}
}

func (f fixture) mustCreate(t *testing.T, ctx context.Context, in dto.CreateIncomeRequestDTO) dto.IncomeDTO {
	t.Helper()
	out, err := f.create.Execute(ctx, in)
	if err != nil {
		t.Fatalf("create income: %v", err)
	}
	return out
}

// salary is a monthly income of 5000.00 on the 5th since January 2026.
func (f fixture) salary(t *testing.T, ctx context.Context) dto.IncomeDTO {
	return f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Salary", Amount: "5000.00", Recurring: true, Recurrence: rule("MONTHLY", "2026-01-05")})
}

func (f fixture) occurrences(t *testing.T, ctx context.Context, from, to string) []dto.IncomeOccurrenceDTO {
	t.Helper()
	out, err := ts.Items(f.list.Execute(ctx, dto.ListIncomesRequestDTO{From: from, To: to}))
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	return out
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

func tagRefs(tags ...entity.Tag) []appdto.TagRefDTO {
	refs := []appdto.TagRefDTO{}
	for _, tg := range tags {
		refs = append(refs, appdto.TagRefDTO{TagID: tg.ID.String()})
	}
	return refs
}
