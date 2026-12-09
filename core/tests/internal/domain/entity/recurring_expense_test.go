package entity_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func TestNewRecurringExpenseCharge(t *testing.T) {
	a := newAccount(t, 1, 9)
	c := newCard(t, a, "9420")
	other := newCard(t, newAccount(t, 1, 9), "1111")
	rule := monthly(t, date(2026, 11, 10))

	rent, err := entity.NewRecurringExpense(a.UserID, "Rent", money(t, "1800"), rule, entity.RecurringExpenseCharge{})
	if err != nil || rent.BankAccountID != nil || rent.CardID != nil || rent.SeriesID != rent.ID {
		t.Fatalf("cash recurring expense = %+v, %v", rent, err)
	}
	sub, err := entity.NewRecurringExpense(a.UserID, "Streaming", money(t, "39.90"), rule, entity.RecurringExpenseCharge{Account: &a, Card: &c})
	if err != nil || *sub.BankAccountID != a.ID || *sub.CardID != c.ID {
		t.Fatalf("card recurring expense = %+v, %v", sub, err)
	}

	for name, charge := range map[string]entity.RecurringExpenseCharge{
		"card without account": {Card: &c},
		"card of other acct":   {Account: &a, Card: &other},
	} {
		if _, err := entity.NewRecurringExpense(a.UserID, "X", money(t, "1"), rule, charge); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}

func TestRecurringExpenseSplitChangesCharge(t *testing.T) {
	a := newAccount(t, 1, 9)
	rent, _ := entity.NewRecurringExpense(a.UserID, "Rent", money(t, "1800"), monthly(t, date(2026, 1, 10)), entity.RecurringExpenseCharge{})

	ended, next, err := rent.SplitAt(date(2026, 5, 1), entity.RecurringExpenseChanges{Charge: &entity.RecurringExpenseCharge{Account: &a}})
	if err != nil {
		t.Fatalf("SplitAt: %v", err)
	}
	if ended.BankAccountID != nil || *ended.Recurrence.End != date(2026, 4, 30) {
		t.Errorf("ended segment = %+v", ended)
	}
	if next.BankAccountID == nil || *next.BankAccountID != a.ID || next.Recurrence.Start != date(2026, 5, 10) || next.SeriesID != rent.SeriesID {
		t.Errorf("next segment = %+v", next)
	}
}
