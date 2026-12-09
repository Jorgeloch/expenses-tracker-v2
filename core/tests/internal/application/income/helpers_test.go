package income_test

import (
	"context"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	create income.CreateIncome
	list   income.ListIncomes
	get    income.GetIncome
	series income.GetIncomeSeries
	update income.UpdateIncome
	stop   income.StopIncome
	delete income.DeleteIncome
	set    income.SetIncomeOccurrence
	clear  income.ClearIncomeOccurrence
}

// newFixture wires the use cases with "today" fixed on 2026-12-08.
func newFixture() fixture {
	r := ts.NewRepositories()
	return fixture{
		repos:  r,
		create: income.CreateIncome{Incomes: r.Incomes},
		list:   income.ListIncomes{Incomes: r.Incomes, Overrides: r.Overrides},
		get:    income.GetIncome{Incomes: r.Incomes},
		series: income.GetIncomeSeries{Incomes: r.Incomes},
		update: income.UpdateIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tx: r.Tx, Clock: ts.FixedClock(2026, 12, 8)},
		stop:   income.StopIncome{Incomes: r.Incomes, Tx: r.Tx},
		delete: income.DeleteIncome{Incomes: r.Incomes, Overrides: r.Overrides, Tx: r.Tx},
		set:    income.SetIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},
		clear:  income.ClearIncomeOccurrence{Incomes: r.Incomes, Overrides: r.Overrides},
	}
}

func rule(frequency string, start string) *appdto.RecurrenceDTO {
	return &appdto.RecurrenceDTO{Frequency: frequency, Interval: 1, Start: start}
}

func (f fixture) mustCreate(t *testing.T, ctx context.Context, in dto.CreateIncomeRequestDTO) dto.IncomeDTO {
	t.Helper()
	out, err := f.create.Execute(ctx, in)
	if err != nil {
		t.Fatalf("create income: %v", err)
	}
	return out
}

// salary is a monthly income of 5000.00 on the 5th since January 2026.
func (f fixture) salary(t *testing.T, ctx context.Context) dto.IncomeDTO {
	return f.mustCreate(t, ctx, dto.CreateIncomeRequestDTO{Description: "Salary", Amount: "5000.00", Recurring: true, Recurrence: rule("MONTHLY", "2026-01-05")})
}

func (f fixture) occurrences(t *testing.T, ctx context.Context, from, to string) []dto.IncomeOccurrenceDTO {
	t.Helper()
	out, err := ts.Items(f.list.Execute(ctx, dto.ListIncomesRequestDTO{From: from, To: to}))
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	return out
}
