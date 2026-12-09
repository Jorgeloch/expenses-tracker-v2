package income_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestCreateIncome(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)

	one := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Bonus", Amount: "300", Date: ts.Ptr("2026-12-20")})
	if one.Recurring || *one.Date != "2026-12-20" || one.Recurrence != nil || one.Amount != "300.00" {
		t.Errorf("standalone = %+v", one)
	}
	salary := f.salary(t, ctx)
	if !salary.Recurring || salary.Date != nil || salary.Recurrence.Frequency != "MONTHLY" || salary.SeriesID != salary.ID {
		t.Errorf("recurring = %+v", salary)
	}
}

func TestCreateIncomeFlagMustMatchFields(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	for name, in := range map[string]dto.CreateIncomeRequestDTO{
		"recurring with a date":   {Description: "X", Amount: "1", Recurring: true, Date: ts.Ptr("2026-01-01"), Recurrence: rule("MONTHLY", "2026-01-01")},
		"recurring without rule":  {Description: "X", Amount: "1", Recurring: true},
		"standalone with a rule":  {Description: "X", Amount: "1", Date: ts.Ptr("2026-01-01"), Recurrence: rule("MONTHLY", "2026-01-01")},
		"standalone without date": {Description: "X", Amount: "1"},
		"bad frequency":           {Description: "X", Amount: "1", Recurring: true, Recurrence: rule("DAILY", "2026-01-01")},
	} {
		if _, err := f.create.Execute(ctx, in); !errors.Is(err, domainerr.ErrValidation) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}

func TestCreateIncomeRunsTheTagRules(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	tag := f.tag(t, ctx, "Work", false)
	f.rule(t, ctx, "salary", tag)

	got := f.salary(t, ctx)
	if len(got.Tags) != 1 || got.Tags[0].Name != "Work" || got.Tags[0].Source != "RULE" {
		t.Errorf("recurring income tags = %+v", got.Tags)
	}
	standalone := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Salary bonus", Amount: "1.00", Date: ts.Ptr("2026-11-01")})
	if len(standalone.Tags) != 1 {
		t.Errorf("standalone income tags = %+v", standalone.Tags)
	}
	plain := f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Gift", Amount: "1.00", Date: ts.Ptr("2026-11-01")})
	if plain.Tags == nil || len(plain.Tags) != 0 {
		t.Errorf("no matching rule: %#v, want []", plain.Tags)
	}
}
