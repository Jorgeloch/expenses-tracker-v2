package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestResolveInvoiceCompetence(t *testing.T) {
	nubank := newAccount(t, 1, 9) // closes on the 1st, due on the 9th
	purchases := []vo.InvoiceLine{
		line("nubank", date(2026, 10, 2), 100, "A", "", vo.Purchase, 0, 0),
		line("nubank", date(2026, 10, 31), 100, "B", "", vo.Fee, 0, 0),
		line("nubank", date(2026, 3, 10), 100, "C", "", vo.Purchase, 8, 10), // installments don't count
	}
	if got, _ := service.ResolveInvoiceCompetence(nubank, purchases, nil); got != ym(2026, time.November) {
		t.Errorf("inferred = %s, want 2026-11", got)
	}

	// Closing day set to the 8th, but the bank closed later: the two purchases on the 8th
	// don't move the invoice to December.
	inter := newAccount(t, 8, 15)
	offByOne := []vo.InvoiceLine{
		line("inter", date(2026, 10, 10), 100, "A", "", vo.Purchase, 0, 0),
		line("inter", date(2026, 11, 2), 100, "B", "", vo.Purchase, 0, 0),
		line("inter", date(2026, 11, 7), 100, "C", "", vo.Purchase, 0, 0),
		line("inter", date(2026, 11, 8), 100, "D", "", vo.Purchase, 0, 0),
		line("inter", date(2026, 11, 8), 100, "E", "", vo.Purchase, 0, 0),
	}
	if got, _ := service.ResolveInvoiceCompetence(inter, offByOne, nil); got != ym(2026, time.November) {
		t.Errorf("most common bill = %s, want 2026-11", got)
	}
	if got, _ := service.ResolveInvoiceCompetence(inter, offByOne[2:], nil); got != ym(2026, time.December) {
		t.Errorf("a tie goes to the later bill, got %s", got)
	}

	requested := ym(2026, time.December)
	if got, _ := service.ResolveInvoiceCompetence(nubank, purchases, &requested); got != requested {
		t.Errorf("requested = %s, want 2026-12", got)
	}

	// Only installments: 8/10 bought on 2026-03-10 → first bill April, 8th bill November.
	onlyInstallments := purchases[2:]
	if got, _ := service.ResolveInvoiceCompetence(nubank, onlyInstallments, nil); got != ym(2026, time.November) {
		t.Errorf("from installments = %s, want 2026-11", got)
	}
	if _, err := service.ResolveInvoiceCompetence(nubank, nil, nil); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("no rows = %v, want validation error", err)
	}
}
