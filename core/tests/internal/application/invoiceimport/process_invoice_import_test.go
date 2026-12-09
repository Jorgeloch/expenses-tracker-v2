package invoiceimport_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestProcessBuildsThePreview(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)

	got := f.process(t, ctx, a.ID.String())
	if got.Status != "CONCLUDED" || *got.Competence != "2026-11" {
		t.Fatalf("import = %+v", got)
	}
	if s := got.Summary; s.Missing != 4 || s.UnknownCard != 1 || s.Matched != 0 || s.Extra != 0 {
		t.Errorf("summary = %+v", s)
	}
	if notebook := got.Rows[2]; notebook.Match != "UNKNOWN_CARD" || *notebook.Installment != "3/12" || *notebook.CardDigits != "2265" {
		t.Errorf("row 2 = %+v", notebook)
	}
	if iof := got.Rows[3]; iof.CardDigits != nil || iof.Kind != "FEE" {
		t.Errorf("row 3 = %+v", iof)
	}
	if files, _ := os.ReadDir(f.kit.Files.Dir()); len(files) != 0 {
		t.Error("the PDF must be deleted once processed")
	}
}

func TestProcessFailures(t *testing.T) {
	for name, tt := range map[string]struct {
		lines     []vo.InvoiceLine
		parserErr error
		want      string
	}{
		"unreadable":    {parserErr: domainerr.Validation("the invoice couldn't be read: Layout não reconhecido"), want: "the invoice couldn't be read: Layout não reconhecido"},
		"internal":      {parserErr: errors.New("exec: uv: not found"), want: "internal error while processing the invoice"},
		"another bank":  {lines: []vo.InvoiceLine{ts.Line(t, "inter", "2026-10-05", "1.00", "X", "", vo.Purchase, nil)}, want: "this invoice is from inter, but the bank account is at nubank"},
		"empty invoice": {lines: nil, want: "no transactions were found in the invoice"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			ctx, _ := ts.UserContext(t)
			a, _ := f.account(t, ctx)
			f.kit.Parser.Lines, f.kit.Parser.Err = tt.lines, tt.parserErr

			got := f.process(t, ctx, a.ID.String())
			if got.Status != "FAILED" || got.Error == nil || *got.Error != tt.want {
				t.Errorf("import = %s %v, want FAILED %q", got.Status, got.Error, tt.want)
			}
		})
	}
}

func TestProcessInterruptedByShutdown(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	id := f.mustUpload(t, ctx, a.ID.String())

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	f.kit.Queue.RunAll(canceled)

	got, _ := f.get.Execute(ctx, id)
	if got.Status != "FAILED" || *got.Error != invoiceimport.InterruptedReason {
		t.Errorf("import = %s %v", got.Status, got.Error)
	}
}

func TestProcessMarksMatchedAndExtraRows(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)

	// The first import adds everything; a second upload of the same invoice matches it all.
	first := f.process(t, ctx, a.ID.String())
	positions := []int{}
	for _, r := range first.Rows {
		positions = append(positions, r.Position)
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(first.ID, positions)); err != nil {
		t.Fatal(err)
	}

	f.kit.Parser.Lines = invoice(t)[:4] // the refund went missing from this copy
	second := f.process(t, ctx, a.ID.String())
	if s := second.Summary; s.Matched != 4 || s.Missing != 0 || s.UnknownCard != 0 || s.Extra != 1 {
		t.Errorf("second import summary = %+v", s)
	}
	if len(second.Extras) != 1 || second.Extras[0].Description != "Uber" || second.Extras[0].ExpenseID == nil {
		t.Errorf("extras = %+v", second.Extras)
	}
}
