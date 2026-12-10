package report_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	expensedto "github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	incomedto "github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/report"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag"
	tagdto "github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// fixture wires the use cases with "today" fixed on 2026-12-09.
type fixture struct {
	repos    *ts.Repositories
	report   report.GetTagReport
	expenses expense.CreateExpense
	tagExp   expense.SetExpenseTags
	incomes  income.CreateIncome
	tagInc   income.SetIncomeTags
	newTag   tag.CreateTag
}

func newFixture() fixture {
	r := ts.NewRepositories()
	tagger := ts.NewTagger(r)
	return fixture{
		repos:    r,
		report:   report.GetTagReport{Tags: r.Tags, Assignments: r.TagAssignments, History: ts.NewHistory(r), Clock: application.Clock(ts.FixedClock(2026, 12, 9))},
		expenses: expense.CreateExpense{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		tagExp:   expense.SetExpenseTags{Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		incomes:  income.CreateIncome{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		tagInc:   income.SetIncomeTags{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		newTag:   tag.CreateTag{Tags: r.Tags},
	}
}

func (f fixture) tag(t *testing.T, ctx context.Context, name string, person bool) tagdto.TagDTO {
	t.Helper()
	tg, err := f.newTag.Execute(ctx, tagdto.CreateTagRequestDTO{Name: name, IsPerson: person})
	if err != nil {
		t.Fatal(err)
	}
	return tg
}

func (f fixture) cash(t *testing.T, ctx context.Context, amount, date, kind string, tags ...string) {
	t.Helper()
	e, err := f.expenses.Execute(ctx, expensedto.CreateExpenseRequestDTO{Description: "Dinner", Amount: amount, Method: "CASH", Kind: kind, Date: date})
	if err != nil {
		t.Fatal(err)
	}
	refs := []appdto.TagRefDTO{}
	for _, id := range tags {
		refs = append(refs, appdto.TagRefDTO{TagID: id})
	}
	if _, err := f.tagExp.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: refs}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) income(t *testing.T, ctx context.Context, amount, date string, tags ...string) {
	t.Helper()
	in, err := f.incomes.Execute(ctx, incomedto.CreateIncomeRequestDTO{Description: "Pix", Amount: amount, Date: &date})
	if err != nil {
		t.Fatal(err)
	}
	refs := []appdto.TagRefDTO{}
	for _, id := range tags {
		refs = append(refs, appdto.TagRefDTO{TagID: id})
	}
	if _, err := f.tagInc.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: in.ID, Tags: refs}); err != nil {
		t.Fatal(err)
	}
}
