package persistence_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestOccurrenceOverrideRepository(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.OccurrenceOverrideRepository{DB: db}
	incomes := persistence.IncomeRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")

	rule, _ := valueobject.NewRecurrence(valueobject.Monthly, 1, day(2026, 1, 5), nil)
	salary, _ := entity.NewRecurringIncome(me.ID, "Salary", valueobject.NewMoney(500000), rule)
	_ = incomes.Create(ctx, salary)
	raise := valueobject.NewMoney(550000)
	_, next, _ := salary.SplitAt(day(2026, 4, 1), entity.IncomeChanges{Amount: &raise})
	_ = incomes.Create(ctx, next)

	bonus := valueobject.NewMoney(620000)
	march, _ := entity.NewOccurrenceOverride(entity.OverrideOfIncome, salary.ID, rule, day(2026, 3, 5), &bonus, false)
	may, _ := entity.NewOccurrenceOverride(entity.OverrideOfIncome, salary.ID, rule, day(2026, 5, 5), nil, true)
	for _, o := range []entity.OccurrenceOverride{march, may} {
		if err := repo.Save(ctx, o); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	// Saving the same occurrence again replaces it instead of clashing with the unique index.
	replaced, _ := entity.NewOccurrenceOverride(entity.OverrideOfIncome, salary.ID, rule, day(2026, 3, 5), nil, true)
	if err := repo.Save(ctx, replaced); err != nil {
		t.Fatalf("Save again: %v", err)
	}

	list, _ := repo.ListByParents(ctx, entity.OverrideOfIncome, []valueobject.ID{salary.ID})
	if len(list) != 2 || !list[0].Skipped || list[0].Amount != nil {
		t.Fatalf("ListByParents = %+v", list)
	}

	if err := repo.Move(ctx, entity.OverrideOfIncome, salary.ID, next.ID, day(2026, 4, 1)); err != nil {
		t.Fatalf("Move: %v", err)
	}
	if moved, _ := repo.ListByParents(ctx, entity.OverrideOfIncome, []valueobject.ID{next.ID}); len(moved) != 1 || moved[0].Date != day(2026, 5, 5) {
		t.Errorf("moved = %+v", moved)
	}

	if err := repo.Delete(ctx, entity.OverrideOfIncome, salary.ID, day(2026, 3, 5)); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := repo.Delete(ctx, entity.OverrideOfIncome, salary.ID, day(2026, 3, 5)); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleting twice = %v, want not found", err)
	}
	if err := repo.DeleteByParents(ctx, entity.OverrideOfIncome, []valueobject.ID{salary.ID, next.ID}); err != nil {
		t.Fatalf("DeleteByParents: %v", err)
	}
	if left, _ := repo.ListByParents(ctx, entity.OverrideOfIncome, []valueobject.ID{salary.ID, next.ID}); len(left) != 0 {
		t.Errorf("%d overrides left", len(left))
	}
}
