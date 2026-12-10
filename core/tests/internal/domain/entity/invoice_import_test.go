package entity_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func newImport(t *testing.T) entity.InvoiceImport {
	t.Helper()
	imp, err := entity.NewInvoiceImport(newAccount(t, 1, 9), "/tmp/x/../Nubank_2026-11.pdf", nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return imp
}

func previewRows() []entity.InvoiceRow {
	return []entity.InvoiceRow{
		{Position: 0, Match: vo.Matched},
		{Position: 1, Match: vo.Missing},
		{Position: 2, Match: vo.UnknownCard},
		{Position: 3, Match: vo.Extra},
	}
}

func TestNewInvoiceImport(t *testing.T) {
	imp := newImport(t)
	if imp.Status != vo.ImportQueued || imp.FileName != "Nubank_2026-11.pdf" || imp.ID.IsZero() {
		t.Errorf("unexpected import %+v", imp)
	}
	for in, want := range map[string]string{
		`C:\Users\me\fatura.pdf`:          "fatura.pdf",
		"":                                "invoice.pdf",
		strings.Repeat("a", 300) + ".pdf": strings.Repeat("a", entity.MaxFileNameLength),
	} {
		imp, _ := entity.NewInvoiceImport(newAccount(t, 1, 9), in, nil, time.Now())
		if imp.FileName != want {
			t.Errorf("file name of %q = %q, want %q", in, imp.FileName, want)
		}
	}
}

func TestInvoiceImportLifecycle(t *testing.T) {
	imp := newImport(t)
	if err := imp.StartProcessing(); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("skipping EXTRACTING = %v, want conflict", err)
	}
	if err := imp.StartExtracting(); err != nil {
		t.Fatal(err)
	}
	if err := imp.StartProcessing(); err != nil {
		t.Fatal(err)
	}
	nov := vo.YearMonth{Year: 2026, Month: time.November}
	if err := imp.Conclude(nov, previewRows()); err != nil {
		t.Fatal(err)
	}
	if imp.Status != vo.ImportConcluded || *imp.Competence != nov || len(imp.Rows) != 4 {
		t.Fatalf("concluded = %+v", imp)
	}
	if err := imp.Fail("late"); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("failing a concluded import = %v, want conflict", err)
	}

	for name, positions := range map[string][]int{
		"matched row": {0},
		"extra row":   {3},
		"unknown row": {9},
		"twice":       {1, 1},
	} {
		copy := imp
		if _, err := copy.Confirm(positions); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
	chosen, err := imp.Confirm([]int{2, 1})
	if err != nil || len(chosen) != 2 || chosen[0].Position != 2 || imp.Status != vo.ImportConfirmed {
		t.Fatalf("Confirm = %+v, %v", chosen, err)
	}
	if _, err := imp.Confirm(nil); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("confirming twice = %v, want conflict", err)
	}
}

func TestInvoiceImportFail(t *testing.T) {
	imp := newImport(t)
	if err := imp.Fail(strings.Repeat("x", 600)); err != nil {
		t.Fatal(err)
	}
	if imp.Status != vo.ImportFailed || len(imp.Error) != entity.MaxImportErrorLength {
		t.Errorf("failed = %s, error of %d chars", imp.Status, len(imp.Error))
	}
	if _, err := imp.Confirm(nil); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("confirming a failed import = %v, want conflict", err)
	}

	blank := newImport(t)
	_ = blank.Fail("  ")
	if blank.Error == "" {
		t.Error("a failure always has a message")
	}
}
