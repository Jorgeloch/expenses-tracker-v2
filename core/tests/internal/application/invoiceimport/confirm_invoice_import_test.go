package invoiceimport_test

import (
	"context"
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func confirmRequest(id string, rows []int) dto.ConfirmInvoiceImportRequestDTO {
	var chosen []dto.ConfirmInvoiceRowDTO
	if rows != nil {
		chosen = make([]dto.ConfirmInvoiceRowDTO, 0, len(rows))
		for _, p := range rows {
			chosen = append(chosen, dto.ConfirmInvoiceRowDTO{Position: p})
		}
	}
	return dto.ConfirmInvoiceImportRequestDTO{ID: id, Rows: chosen}
}

func TestConfirmAddsTheChosenRows(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, card := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	// Latam 1/3, Notebook 3/12 (unknown card) and the IOF fee; not the market or the refund.
	got, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{1, 2, 3}))
	if err != nil || got.Status != "CONFIRMED" {
		t.Fatalf("confirm = %+v, %v", got, err)
	}

	expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All))
	if len(expenses) != 3 {
		t.Fatalf("%d expenses added, want 3", len(expenses))
	}
	byName := map[string]repository.ExpenseWithInstallments{}
	for _, e := range expenses {
		byName[e.Expense.Description] = e
		if e.Expense.Source != vo.SourceInvoice || e.Expense.SourceImportID == nil || e.Expense.SourceImportID.String() != preview.ID {
			t.Errorf("%s isn't linked to the import: %+v", e.Expense.Description, e.Expense)
		}
	}

	latam := byName["Latam Dcp"]
	if latam.Expense.Amount != vo.NewMoney(71052) || len(latam.Installments) != 3 || latam.Installments[0].Competence.String() != "2026-11" || *latam.Expense.CardID != card.ID {
		t.Errorf("latam = %+v", latam)
	}
	notebook := byName["Notebook"]
	if len(notebook.Installments) != 12 || notebook.Installments[2].Competence.String() != "2026-11" || notebook.Installments[0].Competence.String() != "2026-09" {
		t.Errorf("notebook installments start %s, 3rd %s", notebook.Installments[0].Competence, notebook.Installments[2].Competence)
	}
	cards, _ := ts.Rows(f.repos.Cards.ListByBankAccount(ctx, user, a.ID, repository.All))
	if len(cards) != 2 || notebook.Expense.CardID == nil || *notebook.Expense.CardID == card.ID {
		t.Errorf("card 2265 must be created for the notebook: cards %+v", cards)
	}
	if iof := byName["IOF"]; iof.Expense.CardID != nil || iof.Expense.Kind != vo.Fee {
		t.Errorf("iof = %+v", iof.Expense)
	}
}

func TestConfirmErrors(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, nil)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("missing rows = %v, want validation error", err)
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{99})); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("unknown row = %v, want validation error", err)
	}
	stranger, _ := ts.UserContext(t)
	if _, err := f.confirm.Execute(stranger, confirmRequest(preview.ID, []int{})); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's import = %v, want not found", err)
	}

	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{})); !errors.Is(err, domainerr.ErrValidation) {
		t.Fatalf("confirm with nothing = %v, want validation error", err)
	}
	if expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All)); len(expenses) != 0 {
		t.Errorf("nothing should be added, got %d", len(expenses))
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{1})); err != nil {
		t.Fatalf("confirm with one row: %v", err)
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{0})); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("second confirm = %v, want conflict", err)
	}

	queued := f.mustUpload(t, ctx, a.ID.String())
	if _, err := f.confirm.Execute(ctx, confirmRequest(queued, []int{})); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("confirming a queued import = %v, want conflict", err)
	}
}

// countingRules counts how many times the enabled rules are listed.
type countingRules struct {
	repository.ITagRuleRepository
	listed int
}

func (c *countingRules) ListEnabled(ctx context.Context, userID vo.ID) ([]entity.TagRule, error) {
	c.listed++
	return c.ITagRuleRepository.ListEnabled(ctx, userID)
}

func tagsByExpense(t *testing.T, f fixture, ctx context.Context, user vo.ID) map[string][]appdto.ItemTagDTO {
	t.Helper()
	expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All))
	ids := make([]vo.ID, len(expenses))
	for i, e := range expenses {
		ids[i] = e.Expense.ID
	}
	loaded, err := f.tagger.Load(ctx, user, vo.TaggedExpense, ids)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]appdto.ItemTagDTO{}
	for _, e := range expenses {
		out[e.Expense.Description] = loaded[e.Expense.ID]
	}
	return out
}

func TestConfirmTagsRowsWithoutExplicitTagsByTheRules(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	lu := f.tag(t, ctx, "Luiza", true)
	half, _ := vo.PercentShare(5000)
	f.rule(t, ctx, "latam", lu, &half, nil)
	f.rule(t, ctx, "iof", lu, nil, nil)
	counter := &countingRules{ITagRuleRepository: f.repos.TagRules}
	f.confirm.Tagger = tagging.Tagger{Tags: f.repos.Tags, Rules: counter, Assignments: f.repos.TagAssignments}
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{1, 2, 3})); err != nil {
		t.Fatal(err)
	}
	tags := tagsByExpense(t, f, ctx, user)
	if l := tags["Latam Dcp"]; len(l) != 1 || l[0].Source != "RULE" || *l[0].Share.Percent != "50.00" {
		t.Errorf("latam tags = %+v", l)
	}
	if l := tags["IOF"]; len(l) != 1 || l[0].Name != "Luiza" || l[0].Share != nil {
		t.Errorf("iof tags = %+v", l)
	}
	if l := tags["Notebook"]; l == nil || len(l) != 0 {
		t.Errorf("notebook tags = %#v, want []", l)
	}
	if counter.listed != 1 {
		t.Errorf("the rules were listed %d times, want once for the whole batch", counter.listed)
	}
}

func TestConfirmWithExplicitTagsUsesExactlyThose(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	lu, other := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "Other", false)
	f.rule(t, ctx, "latam", lu, nil, nil)
	f.rule(t, ctx, "iof", lu, nil, nil)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	twenty := "20"
	req := dto.ConfirmInvoiceImportRequestDTO{ID: preview.ID, Rows: []dto.ConfirmInvoiceRowDTO{
		{Position: 1, Tags: &[]appdto.TagRefDTO{{TagID: other.ID.String()}, {TagID: lu.ID.String(), Share: &appdto.ShareDTO{Percent: &twenty}}}},
		{Position: 3, Tags: &[]appdto.TagRefDTO{}}, // explicitly none, although a rule matches
		{Position: 2}, // no tags field: the rules run (none match)
	}}
	if _, err := f.confirm.Execute(ctx, req); err != nil {
		t.Fatal(err)
	}
	tags := tagsByExpense(t, f, ctx, user)
	latam := tags["Latam Dcp"]
	if len(latam) != 2 || latam[0].Name != "Luiza" || latam[0].Source != "MANUAL" || *latam[0].Share.Percent != "20.00" || latam[1].Name != "Other" || latam[1].Source != "MANUAL" {
		t.Errorf("latam tags = %+v, want exactly the given ones as MANUAL", latam)
	}
	if iof := tags["IOF"]; len(iof) != 0 {
		t.Errorf("tags: [] means none, got %+v", iof)
	}
}

func TestConfirmWithInvalidTagsConfirmsNothing(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	lu, plain := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "Plain", false)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())
	sixty := "60"
	share := &appdto.ShareDTO{Percent: &sixty}

	for name, tags := range map[string][]appdto.TagRefDTO{
		"share on a normal tag": {{TagID: plain.ID.String(), Share: share}},
		"overflow":              {{TagID: lu.ID.String(), Share: share}, {TagID: lu.ID.String()}},
		"unknown tag":           {{TagID: preview.ID}},
		"malformed tag":         {{TagID: "x"}},
	} {
		req := dto.ConfirmInvoiceImportRequestDTO{ID: preview.ID, Rows: []dto.ConfirmInvoiceRowDTO{
			{Position: 3}, {Position: 1, Tags: &tags},
		}}
		if _, err := f.confirm.Execute(ctx, req); !errors.Is(err, domainerr.ErrValidation) {
			t.Fatalf("%s = %v, want validation error", name, err)
		}
		if got, _ := f.get.Execute(ctx, preview.ID); got.Status != "CONCLUDED" {
			t.Errorf("%s: the import is %s, want it still CONCLUDED", name, got.Status)
		}
		if expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All)); len(expenses) != 0 {
			t.Errorf("%s: %d expenses were added", name, len(expenses))
		}
		if cards, _ := ts.Rows(f.repos.Cards.ListByBankAccount(ctx, user, a.ID, repository.All)); len(cards) != 1 {
			t.Errorf("%s: a card was created (%d cards)", name, len(cards))
		}
	}
}

func TestConfirmWithNoRowsIsRefused(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{})); !errors.Is(err, domainerr.ErrValidation) {
		t.Fatalf("confirm [] = %v, want validation error", err)
	}
	if got, _ := f.get.Execute(ctx, preview.ID); got.Status != "CONCLUDED" {
		t.Errorf("the import is %s, want it still CONCLUDED", got.Status)
	}
	if expenses, _ := ts.Rows(f.repos.Expenses.ListByUser(ctx, user, repository.ExpenseFilter{}, repository.All)); len(expenses) != 0 {
		t.Errorf("%d expenses were added", len(expenses))
	}
	if got, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{1})); err != nil || got.Status != "CONFIRMED" {
		t.Errorf("a later confirm with a row = %+v, %v", got, err)
	}
}
