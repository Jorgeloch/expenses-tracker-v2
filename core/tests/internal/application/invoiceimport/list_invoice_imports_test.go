package invoiceimport_test

import (
	"testing"

	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListInvoiceImports(t *testing.T) {
	f := newFixture(t)
	ctx, _ := ts.UserContext(t)
	a, _ := f.account(t, ctx)
	f.kit.Parser.Lines = invoice(t)
	first := f.process(t, ctx, a.ID.String())
	second := f.mustUpload(t, ctx, a.ID.String())

	list, err := f.list.Execute(ctx)
	if err != nil || len(list) != 2 || list[0].ID != second || list[1].ID != first.ID {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if list[1].Rows != nil || list[1].Summary != nil {
		t.Error("listings leave the previews out")
	}
	other, _ := ts.UserContext(t)
	if mine, _ := f.list.Execute(other); len(mine) != 0 {
		t.Errorf("another user sees %d imports", len(mine))
	}
}
