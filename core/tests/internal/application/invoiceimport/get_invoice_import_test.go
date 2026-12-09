package invoiceimport_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestGetInvoiceImport(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	id := f.mustUpload(t, ctx, a.ID.String())

	if got, err := f.get.Execute(ctx, id); err != nil || got.ID != id || got.Rows != nil {
		t.Errorf("get = %+v, %v", got, err)
	}
	stranger, _ := ts.UserContext(t)
	if _, err := f.get.Execute(stranger, id); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's import = %v, want not found", err)
	}
	if _, err := f.get.Execute(ctx, "nope"); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("malformed ID = %v, want not found", err)
	}
}

// rowOf finds a preview row by its description.
func rowOf(t *testing.T, imp dto.InvoiceImportDTO, description string) dto.InvoiceRowDTO {
	t.Helper()
	for _, r := range imp.Rows {
		if r.Description == description {
			return r
		}
	}
	t.Fatalf("no row %q in %+v", description, imp.Rows)
	return dto.InvoiceRowDTO{}
}

func TestGetInvoiceImportSuggestsTagsForAddableRows(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, card := f.account(t, ctx)
	lu, plain := f.tag(t, ctx, "Luiza", true), f.tag(t, ctx, "Shopping", false)
	half, _ := vo.PercentShare(5000)
	f.rule(t, ctx, "latam", lu, &half, nil)
	f.rule(t, ctx, "notebook", plain, nil, &card) // needs card 9420: the notebook is on 2265
	f.rule(t, ctx, "iof", plain, nil, nil)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	latam := rowOf(t, preview, "Latam Dcp")
	if len(latam.SuggestedTags) != 1 || latam.SuggestedTags[0].Name != "Luiza" || latam.SuggestedTags[0].Source != "RULE" || *latam.SuggestedTags[0].Share.Percent != "50.00" {
		t.Errorf("latam suggestions = %+v", latam.SuggestedTags)
	}
	if nb := rowOf(t, preview, "Notebook"); nb.Match != "UNKNOWN_CARD" || len(nb.SuggestedTags) != 0 {
		t.Errorf("an unknown card matches only rules without a card condition, got %+v", nb.SuggestedTags)
	}
	if iof := rowOf(t, preview, "IOF"); len(iof.SuggestedTags) != 1 || iof.SuggestedTags[0].Name != "Shopping" {
		t.Errorf("iof suggestions = %+v", iof.SuggestedTags)
	}
	if market := rowOf(t, preview, "Market"); len(market.SuggestedTags) != 0 {
		t.Errorf("market suggestions = %+v", market.SuggestedTags)
	}

	// Rules created after the upload show up, and nothing is ever stored.
	f.rule(t, ctx, "market", plain, nil, &card)
	again, _ := f.get.Execute(ctx, preview.ID)
	if m := rowOf(t, again, "Market"); len(m.SuggestedTags) != 1 {
		t.Errorf("a rule created after the upload must apply live: %+v", m.SuggestedTags)
	}
	if n := len(f.repos.TagAssignments.Rows); n != 0 {
		t.Errorf("the preview stored %d assignments", n)
	}
}

func TestGetInvoiceImportSuggestsOnlyOnConcludedImports(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.rule(t, ctx, "market", f.tag(t, ctx, "Shopping", false), nil, nil)
	f.kit.Parser.Lines = invoice(t)
	preview := f.process(t, ctx, a.ID.String())

	// Matched rows aren't addable, so they get no suggestions: store the market and reprocess.
	if _, err := f.confirm.Execute(ctx, confirmRequest(preview.ID, []int{1})); err != nil {
		t.Fatal(err)
	}
	confirmed, _ := f.get.Execute(ctx, preview.ID)
	for _, r := range confirmed.Rows {
		if len(r.SuggestedTags) != 0 {
			t.Errorf("a CONFIRMED import has no suggestions: %+v", r)
		}
	}
	queued := f.mustUpload(t, ctx, a.ID.String())
	if got, _ := f.get.Execute(ctx, queued); got.Rows != nil {
		t.Errorf("a queued import has no rows: %+v", got.Rows)
	}
}

func TestGetInvoiceImportMatchedRowsHaveNoSuggestions(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.rule(t, ctx, "market", f.tag(t, ctx, "Shopping", false), nil, nil)
	f.kit.Parser.Lines = invoice(t)
	first := f.process(t, ctx, a.ID.String())
	if _, err := f.confirm.Execute(ctx, confirmRequest(first.ID, []int{0})); err != nil {
		t.Fatal(err)
	}
	second := f.process(t, ctx, a.ID.String())
	market := rowOf(t, second, "Market")
	if market.Match != "MATCHED" || len(market.SuggestedTags) != 0 {
		t.Errorf("market = %+v, want MATCHED without suggestions", market)
	}
}
