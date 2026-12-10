package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// DeleteRecurringExpense soft-deletes the whole series (every segment and their
// overrides). To end a series but keep its past, use StopRecurringExpense.
type DeleteRecurringExpense struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
	Tx                application.TxManager
}

// Execute takes the ID of any segment of the series.
func (uc DeleteRecurringExpense) Execute(ctx context.Context, id string) error {
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, id)
		if err != nil {
			return err
		}
		series, err := uc.RecurringExpenses.ListBySeries(ctx, userID, expense.SeriesID)
		if err != nil {
			return err
		}
		ids := make([]valueobject.ID, len(series))
		for i, s := range series {
			ids[i] = s.ID
		}
		if err := uc.Overrides.DeleteByParents(ctx, entity.OverrideOfRecurringExpense, ids); err != nil {
			return err
		}
		return uc.RecurringExpenses.SoftDeleteSeries(ctx, userID, expense.SeriesID)
	})
}
