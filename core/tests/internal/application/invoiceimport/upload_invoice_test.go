package invoiceimport_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestUploadInvoiceQueuesTheImport(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)

	out, err := f.upload.Execute(ctx, dto.UploadInvoiceRequestDTO{
		BankAccountID: a.ID.String(), Competence: "2026-11", FileName: "Nubank.pdf", File: strings.NewReader(ts.FakePDF),
	})
	if err != nil || out.Status != "QUEUED" || out.ExecutionID == "" {
		t.Fatalf("upload = %+v, %v", out, err)
	}
	if f.kit.Queue.Pending() != 1 {
		t.Errorf("%d jobs queued, want 1", f.kit.Queue.Pending())
	}
	got, _ := f.get.Execute(ctx, out.ExecutionID)
	if got.Status != "QUEUED" || got.FileName != "Nubank.pdf" || got.UploadedAt != "2026-12-08T12:00:00Z" {
		t.Errorf("stored import = %+v", got)
	}
	if files, _ := filepath.Glob(filepath.Join(f.kit.Files.Dir(), "*")); len(files) != 1 {
		t.Errorf("the PDF waits on disk for its job, found %v", files)
	}
}

func TestUploadInvoiceErrors(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	stranger, _ := ts.UserContext(t)
	ok := func(change func(*dto.UploadInvoiceRequestDTO)) dto.UploadInvoiceRequestDTO {
		in := dto.UploadInvoiceRequestDTO{BankAccountID: a.ID.String(), FileName: "x.pdf", File: strings.NewReader(ts.FakePDF)}
		change(&in)
		return in
	}

	tests := map[string]struct {
		ctx  context.Context
		in   dto.UploadInvoiceRequestDTO
		want error
	}{
		"not a PDF": {ctx, ok(func(in *dto.UploadInvoiceRequestDTO) { in.File = strings.NewReader("hello") }), domainerr.ErrValidation},
		"too large": {ctx, ok(func(in *dto.UploadInvoiceRequestDTO) {
			in.File = strings.NewReader(ts.FakePDF + strings.Repeat("x", 2<<10))
		}), domainerr.ErrValidation},
		"no file":           {ctx, ok(func(in *dto.UploadInvoiceRequestDTO) { in.File = nil }), domainerr.ErrValidation},
		"bad competence":    {ctx, ok(func(in *dto.UploadInvoiceRequestDTO) { in.Competence = "11/2026" }), domainerr.ErrValidation},
		"unknown account":   {ctx, ok(func(in *dto.UploadInvoiceRequestDTO) { in.BankAccountID = "nope" }), domainerr.ErrNotFound},
		"another's account": {stranger, ok(func(*dto.UploadInvoiceRequestDTO) {}), domainerr.ErrNotFound},
		"no actor":          {context.Background(), ok(func(*dto.UploadInvoiceRequestDTO) {}), domainerr.ErrUnauthorized},
	}
	for name, tt := range tests {
		if _, err := f.upload.Execute(tt.ctx, tt.in); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", name, err, tt.want)
		}
	}
	if list, _ := ts.Items(f.list.Execute(ctx, dto.ListInvoiceImportsRequestDTO{})); len(list) != 0 {
		t.Errorf("rejected uploads must store nothing, got %d imports", len(list))
	}
	if files, _ := os.ReadDir(f.kit.Files.Dir()); len(files) != 0 {
		t.Errorf("rejected uploads must leave no file, got %d", len(files))
	}
}

func TestUploadInvoiceWithAFullQueue(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Queue.Full = true

	_, err := f.upload.Execute(ctx, dto.UploadInvoiceRequestDTO{BankAccountID: a.ID.String(), File: strings.NewReader(ts.FakePDF)})
	if !errors.Is(err, application.ErrQueueFull) || !errors.Is(err, domainerr.ErrUnavailable) {
		t.Fatalf("upload = %v, want ErrQueueFull", err)
	}
	list, _ := ts.Items(f.list.Execute(ctx, dto.ListInvoiceImportsRequestDTO{}))
	if len(list) != 1 || list[0].Status != "FAILED" || list[0].Error == nil {
		t.Errorf("the rejected import is recorded as failed: %+v", list)
	}
	if files, _ := os.ReadDir(f.kit.Files.Dir()); len(files) != 0 {
		t.Error("its file must be deleted")
	}
}
