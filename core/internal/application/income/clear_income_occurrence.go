package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ClearIncomeOccurrence removes the override of one occurrence, so it follows the rule
// again.
type ClearIncomeOccurrence struct {
	Incomes   repository.IIncomeRepository
	Overrides repository.IOccurrenceOverrideRepository
}

// Execute returns domainerr.ErrNotFound when that occurrence has no override.
func (uc ClearIncomeOccurrence) Execute(ctx context.Context, id, date string) error {
	d, err := valueobject.ParseDate(date)
	if err != nil {
		return err
	}
	_, income, err := findIncome(ctx, uc.Incomes, id)
	if err != nil {
		return err
	}
	return uc.Overrides.Delete(ctx, entity.OverrideOfIncome, income.ID, d)
}
