package entity_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestNewIncomes(t *testing.T) {
	user := newID(t)
	one, err := entity.NewStandaloneIncome(user, " Bonus ", money(t, "300"), date(2026, 12, 20))
	if err != nil || one.IsRecurring || one.Recurrence != nil || one.Description != "Bonus" || one.SeriesID != one.ID {
		t.Fatalf("standalone = %+v, %v", one, err)
	}
	salary, err := entity.NewRecurringIncome(user, "Salary", money(t, "5000"), monthly(t, date(2026, 11, 5)))
	if err != nil || !salary.IsRecurring || salary.Recurrence == nil {
		t.Fatalf("recurring = %+v, %v", salary, err)
	}
	if _, err := entity.NewStandaloneIncome(user, "X", money(t, "0"), date(2026, 1, 1)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("zero amount: %v", err)
	}
}

func TestIncomeSplitAt(t *testing.T) {
	salary, _ := entity.NewRecurringIncome(newID(t), "Salary", money(t, "5000"), monthly(t, date(2026, 1, 5)))
	raise := money(t, "5500")

	ended, next, err := salary.SplitAt(date(2026, 4, 1), entity.IncomeChanges{Amount: &raise})
	if err != nil {
		t.Fatalf("SplitAt: %v", err)
	}
	if ended.ID != salary.ID || *ended.Recurrence.End != date(2026, 3, 31) || ended.Amount != salary.Amount {
		t.Errorf("ended segment = %+v", ended)
	}
	if next.ID == salary.ID || next.SeriesID != salary.SeriesID || next.Recurrence.Start != date(2026, 4, 5) || next.Amount != raise {
		t.Errorf("next segment = %+v (start %v)", next, next.Recurrence.Start)
	}

	early := monthly(t, date(2026, 3, 1))
	if _, _, err := salary.SplitAt(date(2026, 4, 1), entity.IncomeChanges{Recurrence: &early}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a new rule starting before the split date must fail, got %v", err)
	}
	one, _ := entity.NewStandaloneIncome(newID(t), "X", money(t, "1"), date(2026, 1, 1))
	if _, _, err := one.SplitAt(date(2026, 4, 1), entity.IncomeChanges{}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a standalone income can't be split, got %v", err)
	}
}

func TestIncomeChangeAndStop(t *testing.T) {
	one, _ := entity.NewStandaloneIncome(newID(t), "X", money(t, "1"), date(2026, 1, 1))
	rule := monthly(t, date(2026, 1, 1))
	if err := one.Change(entity.IncomeChanges{Recurrence: &rule}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a standalone income can't get a rule in place, got %v", err)
	}
	if err := one.Stop(date(2026, 2, 1)); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a standalone income can't be stopped, got %v", err)
	}

	salary, _ := entity.NewRecurringIncome(newID(t), "Salary", money(t, "5000"), monthly(t, date(2026, 1, 5)))
	newDate := date(2026, 1, 1)
	if err := salary.Change(entity.IncomeChanges{Date: &newDate}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("a recurring income has no date, got %v", err)
	}
	if err := salary.Stop(date(2026, 6, 30)); err != nil || *salary.Recurrence.End != date(2026, 6, 30) {
		t.Errorf("Stop = %v, end %v", err, salary.Recurrence.End)
	}
	if valueobject.FormatDate(*salary.Recurrence.End) != "2026-06-30" {
		t.Error("end not set")
	}
}
