package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestNewCashExpense(t *testing.T) {
	e, err := entity.NewCashExpense(newID(t), entity.ExpenseDetails{Description: " Market ", Amount: money(t, "50.10"), Date: date(2026, 11, 20)})
	if err != nil {
		t.Fatalf("NewCashExpense: %v", err)
	}
	if e.Method != valueobject.Cash || e.Kind != valueobject.Purchase || e.Source != valueobject.SourceManual ||
		e.Description != "Market" || e.BankAccountID != nil || e.InstallmentCount != 0 {
		t.Errorf("unexpected expense %+v", e)
	}
}

func TestNewCreditExpense(t *testing.T) {
	a := newAccount(t, 1, 9)
	c := newCard(t, a, "9420")
	e, err := entity.NewCreditExpense(a, &c, entity.ExpenseDetails{Description: "Notebook", Amount: money(t, "100"), Date: date(2026, 11, 20)}, 3)
	if err != nil {
		t.Fatalf("NewCreditExpense: %v", err)
	}
	if e.UserID != a.UserID || *e.BankAccountID != a.ID || *e.CardID != c.ID || e.InstallmentCount != 3 {
		t.Errorf("unexpected expense %+v", e)
	}
}

func TestExpenseValidation(t *testing.T) {
	a := newAccount(t, 1, 9)
	other := newCard(t, newAccount(t, 1, 9), "1111")
	ok := entity.ExpenseDetails{Description: "X", Amount: money(t, "10"), Date: date(2026, 11, 20)}
	with := func(change func(*entity.ExpenseDetails)) entity.ExpenseDetails { d := ok; change(&d); return d }

	tests := map[string]func() error{
		"no description": func() error {
			_, err := entity.NewCashExpense(newID(t), with(func(d *entity.ExpenseDetails) { d.Description = " " }))
			return err
		},
		"zero amount": func() error {
			_, err := entity.NewCashExpense(newID(t), with(func(d *entity.ExpenseDetails) { d.Amount = valueobject.Money{} }))
			return err
		},
		"negative amount": func() error {
			_, err := entity.NewCashExpense(newID(t), with(func(d *entity.ExpenseDetails) { d.Amount = money(t, "-1") }))
			return err
		},
		"no date": func() error {
			_, err := entity.NewCashExpense(newID(t), with(func(d *entity.ExpenseDetails) { d.Date = time.Time{} }))
			return err
		},
		"bad kind": func() error {
			_, err := entity.NewCashExpense(newID(t), with(func(d *entity.ExpenseDetails) { d.Kind = "PAYMENT" }))
			return err
		},
		"card of other acct": func() error { _, err := entity.NewCreditExpense(a, &other, ok, 1); return err },
		"0 installments":     func() error { _, err := entity.NewCreditExpense(a, nil, ok, 0); return err },
		"73 installments":    func() error { _, err := entity.NewCreditExpense(a, nil, ok, entity.MaxInstallments+1); return err },
		"refund in parts": func() error {
			_, err := entity.NewCreditExpense(a, nil, with(func(d *entity.ExpenseDetails) { d.Kind = valueobject.Refund }), 2)
			return err
		},
	}
	for name, build := range tests {
		if err := build(); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}

func TestSignedAmount(t *testing.T) {
	refund, _ := entity.NewCashExpense(newID(t), entity.ExpenseDetails{Description: "X", Amount: money(t, "10"), Kind: valueobject.Refund, Date: date(2026, 1, 1)})
	if refund.SignedAmount().Cents != -1000 {
		t.Errorf("a refund counts negatively, got %s", refund.SignedAmount())
	}
}
