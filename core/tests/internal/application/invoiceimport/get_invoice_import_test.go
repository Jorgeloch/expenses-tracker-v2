package invoiceimport_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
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
