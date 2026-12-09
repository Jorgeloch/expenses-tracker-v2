package service_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestGenerateInstallments(t *testing.T) {
	account := newAccount(t, 1, 9)
	e, err := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{
		Description: "Notebook", Amount: valueobject.NewMoney(10000), Date: date(2026, 11, 20),
	}, 3)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := service.GenerateInstallments(e, account)
	if err != nil {
		t.Fatalf("GenerateInstallments: %v", err)
	}

	// Bought Nov 20, after closing day 1: first bill is December's; crosses the year.
	want := []struct {
		cents      int64
		competence string
	}{{3334, "2026-12"}, {3333, "2027-01"}, {3333, "2027-02"}}
	if len(parts) != len(want) {
		t.Fatalf("got %d installments", len(parts))
	}
	for i, p := range parts {
		if p.Number != i+1 || p.Total != 3 || p.ExpenseID != e.ID || p.Amount.Cents != want[i].cents || p.Competence.String() != want[i].competence {
			t.Errorf("installment %d = %+v (competence %s)", i+1, p, p.Competence)
		}
	}
}

func TestGenerateInstallmentsCashAndWrongAccount(t *testing.T) {
	account := newAccount(t, 1, 9)
	cash, _ := entity.NewCashExpense(account.UserID, entity.ExpenseDetails{Description: "X", Amount: valueobject.NewMoney(100), Date: date(2026, 1, 1)})
	if parts, err := service.GenerateInstallments(cash, account); err != nil || parts != nil {
		t.Errorf("cash expenses have no installments, got %v, %v", parts, err)
	}
	credit, _ := entity.NewCreditExpense(account, nil, entity.ExpenseDetails{Description: "X", Amount: valueobject.NewMoney(100), Date: date(2026, 1, 1)}, 1)
	if _, err := service.GenerateInstallments(credit, newAccount(t, 1, 9)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("another account must be rejected, got %v", err)
	}
}
