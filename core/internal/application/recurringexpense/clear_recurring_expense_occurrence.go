package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ClearRecurringExpenseOccurrence removes the override of one occurrence, so it follows
// the rule again.
type ClearRecurringExpenseOccurrence struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
}

// Execute returns domainerr.ErrNotFound when that occurrence has no override.
func (uc ClearRecurringExpenseOccurrence) Execute(ctx context.Context, id, date string) error {
	d, err := valueobject.ParseDate(date)
	if err != nil {
		return err
	}
	_, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, id)
	if err != nil {
		return err
	}
	return uc.Overrides.Delete(ctx, entity.OverrideOfRecurringExpense, expense.ID, d)
}
