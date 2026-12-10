package service_test

import (
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestExpenseFromInvoiceRow(t *testing.T) {
	a := newAccount(t, 1, 9)
	card, _ := entity.NewCard(a, "9420", "")
	importID, _ := vo.GenerateID()
	nov := ym(2026, time.November)

	row := entity.InvoiceRow{Line: line("nubank", date(2026, 3, 10), 10000, "Notebook", "9420", vo.Purchase, 8, 10)}
	e, ins, err := service.ExpenseFromInvoiceRow(a, &card, row, nov, importID)
	if err != nil {
		t.Fatal(err)
	}
	if e.Amount != cents(100000) || e.InstallmentCount != 10 || e.Source != vo.SourceInvoice || *e.SourceImportID != importID || *e.CardID != card.ID {
		t.Errorf("expense = %+v", e)
	}
	// 8/10 is on November's bill: 1/10 on April, 10/10 on January.
	if len(ins) != 10 || ins[7].Competence != nov || ins[0].Competence != ym(2026, time.April) || ins[9].Competence != ym(2027, time.January) || ins[0].Amount != cents(10000) {
		t.Errorf("installments: first %+v, 8th %+v, last %+v", ins[0], ins[7], ins[9])
	}

	fee := entity.InvoiceRow{Line: line("nubank", date(2026, 10, 31), 1234, "IOF", "", vo.Fee, 0, 0)}
	e, ins, err = service.ExpenseFromInvoiceRow(a, nil, fee, nov, importID)
	if err != nil || e.Kind != vo.Fee || e.CardID != nil || len(ins) != 1 || ins[0].Competence != nov {
		t.Errorf("fee = %+v %+v, %v", e, ins, err)
	}
}

func TestInvoiceRowAmountAndDescription(t *testing.T) {
	single := line("nubank", date(2026, 10, 5), 5010, "Market", "9420", vo.Purchase, 0, 0)
	if got := service.InvoiceRowAmount(single); got != cents(5010) {
		t.Errorf("single = %v, want 50.10", got)
	}
	// A k/N row is one installment of a purchase of N of them.
	installment := line("nubank", date(2026, 10, 12), 23684, "Latam", "9420", vo.Purchase, 1, 3)
	if got := service.InvoiceRowAmount(installment); got != cents(71052) {
		t.Errorf("1/3 = %v, want 710.52", got)
	}

	a := newAccount(t, 1, 9)
	importID, _ := vo.GenerateID()
	nov := ym(2026, time.November)
	for _, l := range []vo.InvoiceLine{single, installment} {
		e, _, err := service.ExpenseFromInvoiceRow(a, nil, entity.InvoiceRow{Line: l}, nov, importID)
		if err != nil {
			t.Fatal(err)
		}
		if e.Amount != service.InvoiceRowAmount(l) || e.Description != service.InvoiceRowDescription(l) {
			t.Errorf("the expense (%v, %q) differs from what the preview computes (%v, %q)", e.Amount, e.Description, service.InvoiceRowAmount(l), service.InvoiceRowDescription(l))
		}
	}

	long := line("nubank", date(2026, 10, 5), 100, strings.Repeat("é", entity.MaxDescriptionLength+20), "", vo.Purchase, 0, 0)
	if got := []rune(service.InvoiceRowDescription(long)); len(got) != entity.MaxDescriptionLength {
		t.Errorf("a long description is cut to %d runes, got %d", entity.MaxDescriptionLength, len(got))
	}
}
