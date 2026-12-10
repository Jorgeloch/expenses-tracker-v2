package invoiceimport_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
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

func TestProcessMatchesSubscriptionsOfTheAccount(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, card := f.account(t, ctx)
	rule, _ := vo.NewRecurrence(vo.Monthly, 1, ts.MustDate(t, "2026-09-15"), nil)
	sub, err := entity.NewRecurringExpense(a.UserID, "Streaming", ts.MustMoney(t, "50.10"), rule, entity.RecurringExpenseCharge{Account: &a, Card: &card})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.RecurringExpenses.Create(ctx, sub); err != nil {
		t.Fatal(err)
	}
	f.kit.Parser.Lines = invoice(t) // row 0: 50.10 on card 9420 on Oct 5; the subscription is due Oct 15

	got := f.process(t, ctx, a.ID.String())
	if got.Rows[0].Match != "MISSING" {
		t.Errorf("Oct 5 is 10 days from the Oct 15 charge, it shouldn't match: %+v", got.Rows[0])
	}
	if len(got.Extras) != 1 || got.Extras[0].RecurringExpenseID == nil || *got.Extras[0].RecurringExpenseID != sub.ID.String() {
		t.Errorf("the expected Oct 15 charge should be an extra: %+v", got.Extras)
	}

	lines := invoice(t)
	lines[0] = ts.Line(t, "nubank", "2026-10-16", "50.10", "STREAMING", "9420", vo.Purchase, nil)
	f.kit.Parser.Lines = lines
	got = f.process(t, ctx, a.ID.String())
	if r := got.Rows[0]; r.Match != "MATCHED" || r.RecurringExpenseID == nil || r.ExpenseID != nil {
		t.Errorf("a charge a day late matches the subscription: %+v", r)
	}
	if len(got.Extras) != 0 {
		t.Errorf("extras = %+v", got.Extras)
	}
	if _, err := f.confirm.Execute(ctx, confirmRequest(got.ID, []int{0})); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a matched subscription row can't be added: %v", err)
	}
}

// captureLogs sends slog output to a buffer for the rest of the test.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

func TestProcessAfterTheAccountWasErasedWhileQueued(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	id := f.mustUpload(t, ctx, a.ID.String())
	events, cancel := f.kit.Hub.Subscribe(ts.MustID(t, id))
	defer cancel()
	logs := captureLogs(t)

	if err := f.repos.AccountData.Erase(ctx, user); err != nil {
		t.Fatal(err)
	}
	f.kit.Queue.RunAll(context.Background())

	if len(f.kit.Parser.Paths) != 0 {
		t.Error("the parser must not run for an erased import")
	}
	if files, _ := os.ReadDir(f.kit.Files.Dir()); len(files) != 0 {
		t.Error("the PDF must be deleted")
	}
	select {
	case e := <-events:
		t.Errorf("published %+v for an erased import", e)
	default:
	}
	if strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("an import erased while queued is expected, not an error:\n%s", logs)
	}
}

// erasingParser erases the user's account while the parser runs.
type erasingParser struct {
	inner *ts.FakeParser
	erase func()
}

func (p erasingParser) Parse(ctx context.Context, path string) ([]vo.InvoiceLine, error) {
	p.erase()
	return p.inner.Parse(ctx, path)
}

func TestProcessAfterTheAccountWasErasedWhileExtracting(t *testing.T) {
	f := newFixture(t)
	ctx, user := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	var parser application.InvoiceParser = erasingParser{inner: f.kit.Parser, erase: func() {
		if err := f.repos.AccountData.Erase(ctx, user); err != nil {
			t.Error(err)
		}
	}}
	f.upload.Process.Parser = parser
	id := f.mustUpload(t, ctx, a.ID.String())
	events, cancel := f.kit.Hub.Subscribe(ts.MustID(t, id))
	defer cancel()
	captureLogs(t)

	f.kit.Queue.RunAll(context.Background())

	var last application.ProgressEvent
	for e := range events {
		last = e
		if e.Status == vo.ImportConcluded {
			t.Fatal("an erased import was published as CONCLUDED")
		}
	}
	if last.Status != vo.ImportFailed {
		t.Errorf("last event = %+v, want FAILED", last)
	}
	if files, _ := os.ReadDir(f.kit.Files.Dir()); len(files) != 0 {
		t.Error("the PDF must be deleted")
	}
	// The import stays deleted and nothing was stored under it.
	if _, err := f.get.Execute(ctx, id); err == nil {
		t.Error("the erased import is readable")
	}
	for _, row := range f.repos.InvoiceImports.Rows {
		if !row.Deleted || len(row.Value.Rows) != 0 {
			t.Errorf("import stored as %+v, want deleted with no rows", row)
		}
	}
}
