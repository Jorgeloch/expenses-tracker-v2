package invoiceimport_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	ii "github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos   *ts.Repositories
	tagger  tagging.Tagger
	kit     *ts.ImportKit
	upload  ii.UploadInvoice
	list    ii.ListInvoiceImports
	get     ii.GetInvoiceImport
	watch   ii.WatchInvoiceImport
	confirm ii.ConfirmInvoiceImport
}

func newFixture(t *testing.T) fixture {
	r := ts.NewRepositories()
	k := ts.NewImportKit(t)
	tagger := ts.NewTagger(r)
	return fixture{
		repos:  r,
		tagger: tagger,
		kit:    k,
		upload: ii.UploadInvoice{
			Accounts: r.BankAccounts, Imports: r.InvoiceImports, Files: k.Files, Queue: k.Queue, Hub: k.Hub,
			Clock: ts.FixedClock(2026, time.December, 8), MaxBytes: 1 << 10,
			Process: ii.ProcessInvoiceImport{
				Imports: r.InvoiceImports, Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses,
				Recurring: r.RecurringExpenses, Overrides: r.Overrides,
				Parser: k.Parser, Files: k.Files, Hub: k.Hub,
			},
		},
		list:    ii.ListInvoiceImports{Imports: r.InvoiceImports},
		get:     ii.GetInvoiceImport{Imports: r.InvoiceImports, Tagger: tagger},
		watch:   ii.WatchInvoiceImport{Imports: r.InvoiceImports, Hub: k.Hub},
		confirm: ii.ConfirmInvoiceImport{Imports: r.InvoiceImports, Accounts: r.BankAccounts, Cards: r.Cards, Expenses: r.Expenses, Tagger: tagger, Hub: k.Hub, Tx: r.Tx},
	}
}

// account stores a Nubank account (closes on the 1st, due on the 9th) with card 9420.
func (f fixture) account(t *testing.T, ctx context.Context) (entity.BankAccount, entity.Card) {
	t.Helper()
	user, _ := actor.From(ctx)
	a, _ := entity.NewBankAccount(user, "nubank", "", 1, 9)
	_ = f.repos.BankAccounts.Create(ctx, a)
	c, _ := entity.NewCard(a, "9420", "")
	_ = f.repos.Cards.Create(ctx, c)
	return a, c
}

// invoice is a November 2026 Nubank invoice:
//
//	0 Market 50.10 (card 9420)       3 IOF 1.23 (no card, fee)
//	1 Latam 1/3 236.84 (card 9420)   4 Uber refund 19.90 (card 9420)
//	2 Notebook 3/12 100.00 (card 2265, not registered)
func invoice(t *testing.T) []vo.InvoiceLine {
	return []vo.InvoiceLine{
		ts.Line(t, "nubank", "2026-10-05", "50.10", "Market", "9420", vo.Purchase, nil),
		ts.Line(t, "nubank", "2026-10-12", "236.84", "Latam Dcp", "9420", vo.Purchase, &vo.InstallmentRef{Number: 1, Total: 3}),
		ts.Line(t, "nubank", "2026-08-20", "100.00", "Notebook", "2265", vo.Purchase, &vo.InstallmentRef{Number: 3, Total: 12}),
		ts.Line(t, "nubank", "2026-10-31", "1.23", "IOF", "", vo.Fee, nil),
		ts.Line(t, "nubank", "2026-10-20", "19.90", "Uber", "9420", vo.Refund, nil),
	}
}

func (f fixture) mustUpload(t *testing.T, ctx context.Context, accountID string) string {
	t.Helper()
	out, err := f.upload.Execute(ctx, dto.UploadInvoiceRequestDTO{BankAccountID: accountID, FileName: "Nubank.pdf", File: strings.NewReader(ts.FakePDF)})
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	return out.ExecutionID
}

// process uploads the invoice and runs the queued job.
func (f fixture) process(t *testing.T, ctx context.Context, accountID string) dto.InvoiceImportDTO {
	t.Helper()
	id := f.mustUpload(t, ctx, accountID)
	f.kit.Queue.RunAll(context.Background())
	out, err := f.get.Execute(ctx, id)
	if err != nil {
		t.Fatal(err)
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

// rule stores an enabled rule giving the tag (with an optional share) to descriptions
// containing text; withCard restricts it to the card (and its account).
func (f fixture) rule(t *testing.T, ctx context.Context, text string, tag entity.Tag, share *vo.Share, withCard *entity.Card) entity.TagRule {
	t.Helper()
	user, _ := actor.From(ctx)
	cond, err := vo.NewDescriptionCondition("CONTAINS", text)
	if err != nil {
		t.Fatal(err)
	}
	conditions := entity.RuleConditions{Description: &cond}
	if withCard != nil {
		conditions.CardID, conditions.BankAccountID = &withCard.ID, &withCard.BankAccountID
	}
	name := "rule " + text
	r, err := entity.NewTagRule(user, entity.TagRuleDetails{
		Name: &name, Conditions: &conditions, Actions: &[]entity.RuleAction{{TagID: tag.ID, Share: share}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.TagRules.Create(ctx, r); err != nil {
		t.Fatal(err)
	}
	return r
}
