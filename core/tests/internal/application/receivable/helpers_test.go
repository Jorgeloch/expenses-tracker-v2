package receivable_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	expensedto "github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	incomedto "github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag"
	tagdto "github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// fixture wires the use cases with "today" fixed on 2026-12-09.
type fixture struct {
	repos    *ts.Repositories
	list     receivable.ListReceivables
	lines    receivable.ListReceivableLines
	expenses expense.CreateExpense
	tagExp   expense.SetExpenseTags
	incomes  income.CreateIncome
	tagInc   income.SetIncomeTags
	recur    recurringexpense.CreateRecurringExpense
	tagRec   recurringexpense.SetRecurringExpenseTags
	newTag   tag.CreateTag
}

func newFixture() fixture {
	r := ts.NewRepositories()
	tagger := ts.NewTagger(r)
	history := ts.NewHistory(r)
	clock := application.Clock(ts.FixedClock(2026, 12, 9))
	return fixture{
		repos:    r,
		list:     receivable.ListReceivables{Tags: r.Tags, Assignments: r.TagAssignments, History: history, Clock: clock},
		lines:    receivable.ListReceivableLines{Tags: r.Tags, Assignments: r.TagAssignments, History: history, Clock: clock},
		expenses: expense.CreateExpense{Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		tagExp:   expense.SetExpenseTags{Expenses: r.Expenses, Tagger: tagger, Tx: r.Tx},
		incomes:  income.CreateIncome{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		tagInc:   income.SetIncomeTags{Incomes: r.Incomes, Tagger: tagger, Tx: r.Tx},
		recur:    recurringexpense.CreateRecurringExpense{Accounts: r.BankAccounts, Cards: r.Cards, RecurringExpenses: r.RecurringExpenses, Tagger: tagger, Tx: r.Tx},
		tagRec:   recurringexpense.SetRecurringExpenseTags{RecurringExpenses: r.RecurringExpenses, Tagger: tagger, Tx: r.Tx},
		newTag:   tag.CreateTag{Tags: r.Tags},
	}
}

// account stores an account closing on the 8th and due on the 15th.
func (f fixture) account(t *testing.T, ctx context.Context) entity.BankAccount {
	t.Helper()
	user, _ := actor.From(ctx)
	a, err := entity.NewBankAccount(user, "nubank", "", 8, 15)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.BankAccounts.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	return a
}

func (f fixture) tag(t *testing.T, ctx context.Context, name string, person bool) tagdto.TagDTO {
	t.Helper()
	tg, err := f.newTag.Execute(ctx, tagdto.CreateTagRequestDTO{Name: name, IsPerson: person})
	if err != nil {
		t.Fatal(err)
	}
	return tg
}

// purchase creates a credit expense on the account and tags it.
func (f fixture) purchase(t *testing.T, ctx context.Context, account entity.BankAccount, amount, date string, installments int, tags ...appdto.TagRefDTO) expensedto.ExpenseDTO {
	t.Helper()
	accountID := account.ID.String()
	e, err := f.expenses.Execute(ctx, expensedto.CreateExpenseRequestDTO{
		Description: "Phone", Amount: amount, Method: "CREDIT", Date: date,
		BankAccountID: &accountID, Installments: ts.Ptr(installments),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) > 0 {
		if e, err = f.tagExp.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: e.ID, Tags: tags}); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (f fixture) repayment(t *testing.T, ctx context.Context, amount, date string, tags ...appdto.TagRefDTO) incomedto.IncomeDTO {
	t.Helper()
	in, err := f.incomes.Execute(ctx, incomedto.CreateIncomeRequestDTO{Description: "Pix", Amount: amount, Date: &date})
	if err != nil {
		t.Fatal(err)
	}
	if in, err = f.tagInc.Execute(ctx, appdto.SetItemTagsRequestDTO{ID: in.ID, Tags: tags}); err != nil {
		t.Fatal(err)
	}
	return in
}

func ref(tagID string) appdto.TagRefDTO { return appdto.TagRefDTO{TagID: tagID} }

func refPercent(tagID, percent string) appdto.TagRefDTO {
	return appdto.TagRefDTO{TagID: tagID, Share: &appdto.ShareDTO{Percent: &percent}}
}
