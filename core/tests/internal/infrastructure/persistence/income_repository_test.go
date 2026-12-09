package persistence_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestIncomeRepository(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.IncomeRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")

	rule, _ := valueobject.NewRecurrence(valueobject.Monthly, 1, day(2026, 1, 5), nil)
	salary, _ := entity.NewRecurringIncome(me.ID, "Salary", valueobject.NewMoney(500000), rule)
	bonus, _ := entity.NewStandaloneIncome(me.ID, "Bonus", valueobject.NewMoney(30000), day(2026, 3, 20))
	old, _ := entity.NewStandaloneIncome(me.ID, "Old", valueobject.NewMoney(100), day(2025, 3, 20))
	for _, i := range []entity.Income{salary, bonus, old} {
		if err := repo.Create(ctx, i); err != nil {
			t.Fatalf("Create %s: %v", i.Description, err)
		}
	}

	got, err := repo.FindByID(ctx, me.ID, salary.ID)
	if err != nil || got.Recurrence == nil || got.Recurrence.Start != rule.Start || got.Recurrence.End != nil || got.Date != (salary.Date) {
		t.Fatalf("FindByID = %+v, %v", got, err)
	}

	inRange, _ := repo.ListInRange(ctx, me.ID, day(2026, 3, 1), day(2026, 3, 31))
	if len(inRange) != 2 {
		t.Errorf("ListInRange = %d incomes, want salary and bonus", len(inRange))
	}

	// Split the salary: the old segment ends, a new one of the same series starts.
	raise := valueobject.NewMoney(550000)
	ended, next, _ := salary.SplitAt(day(2026, 4, 1), entity.IncomeChanges{Amount: &raise})
	if err := repo.Update(ctx, ended); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := repo.Create(ctx, next); err != nil {
		t.Fatalf("Create next: %v", err)
	}
	series, _ := repo.ListBySeries(ctx, me.ID, salary.SeriesID)
	if len(series) != 2 || *series[0].Recurrence.End != day(2026, 3, 31) || series[1].Amount != raise {
		t.Errorf("ListBySeries = %+v", series)
	}
	// Before the split only the old segment is active.
	if feb, _ := repo.ListInRange(ctx, me.ID, day(2026, 2, 1), day(2026, 2, 28)); len(feb) != 1 || feb[0].ID != salary.ID {
		t.Errorf("February = %+v", feb)
	}

	if err := repo.SoftDeleteSeries(ctx, me.ID, salary.SeriesID); err != nil {
		t.Fatalf("SoftDeleteSeries: %v", err)
	}
	if _, err := repo.FindByID(ctx, me.ID, next.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("segment still visible after deleting the series: %v", err)
	}
}

func TestIncomeRepositoryListInRangeFromTheBeginning(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.IncomeRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	old, _ := entity.NewStandaloneIncome(me.ID, "Old", valueobject.NewMoney(100), day(2001, 1, 1))
	rule, _ := valueobject.NewRecurrence(valueobject.Monthly, 1, day(2010, 1, 5), nil)
	salary, _ := entity.NewRecurringIncome(me.ID, "Salary", valueobject.NewMoney(500000), rule)
	future, _ := entity.NewStandaloneIncome(me.ID, "Future", valueobject.NewMoney(100), day(2030, 1, 1))
	for _, in := range []entity.Income{old, salary, future} {
		if err := repo.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	// The projection reads the whole history with a zero start.
	got, err := repo.ListInRange(ctx, me.ID, time.Time{}, day(2026, 12, 31))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d incomes, want the old one and the salary", len(got))
	}
}
