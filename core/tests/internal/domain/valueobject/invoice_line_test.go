package valueobject_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestNewInvoiceLine(t *testing.T) {
	ok := vo.InvoiceLine{Bank: " nubank ", Date: date(2026, 10, 5), Amount: vo.NewMoney(5010), Description: " Market ", CardDigits: "9420", Kind: vo.Purchase}
	l, err := vo.NewInvoiceLine(ok)
	if err != nil || l.Bank != "nubank" || l.Description != "Market" || l.InInstallments() {
		t.Fatalf("NewInvoiceLine = %+v, %v", l, err)
	}

	single := ok
	single.Installment = &vo.InstallmentRef{Number: 1, Total: 1}
	if l, _ := vo.NewInvoiceLine(single); l.Installment != nil {
		t.Error(`"1/1" should be a plain purchase`)
	}
	split := ok
	split.Installment = &vo.InstallmentRef{Number: 2, Total: 12}
	if l, _ := vo.NewInvoiceLine(split); !l.InInstallments() {
		t.Error("2/12 is in installments")
	}

	with := func(change func(*vo.InvoiceLine)) vo.InvoiceLine { l := ok; change(&l); return l }
	for name, l := range map[string]vo.InvoiceLine{
		"no bank":         with(func(l *vo.InvoiceLine) { l.Bank = "" }),
		"zero amount":     with(func(l *vo.InvoiceLine) { l.Amount = vo.Money{} }),
		"no description":  with(func(l *vo.InvoiceLine) { l.Description = " " }),
		"3 card digits":   with(func(l *vo.InvoiceLine) { l.CardDigits = "942" }),
		"bad kind":        with(func(l *vo.InvoiceLine) { l.Kind = "PAYMENT" }),
		"installment 3/2": with(func(l *vo.InvoiceLine) { l.Installment = &vo.InstallmentRef{Number: 3, Total: 2} }),
		"installment 0/2": with(func(l *vo.InvoiceLine) { l.Installment = &vo.InstallmentRef{Number: 0, Total: 2} }),
	} {
		if _, err := vo.NewInvoiceLine(l); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}
