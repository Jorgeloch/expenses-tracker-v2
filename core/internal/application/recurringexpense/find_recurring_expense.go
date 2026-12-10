package recurringexpense

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// findRecurringExpense loads the acting user's recurring expense by its ID as given in the
// request.
func findRecurringExpense(ctx context.Context, expenses repository.IRecurringExpenseRepository, id string) (valueobject.ID, entity.RecurringExpense, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return valueobject.ID{}, entity.RecurringExpense{}, err
	}
	expenseID, err := application.ParseResourceID(id, "recurring expense")
	if err != nil {
		return valueobject.ID{}, entity.RecurringExpense{}, err
	}
	expense, err := expenses.FindByID(ctx, userID, expenseID)
	return userID, expense, err
}

// latestSegment returns the newest segment of the series: its amount is what the series'
// person shares are measured against.
func latestSegment(ctx context.Context, expenses repository.IRecurringExpenseRepository, userID, seriesID valueobject.ID) (entity.RecurringExpense, error) {
	series, err := expenses.ListBySeries(ctx, userID, seriesID)
	if err != nil {
		return entity.RecurringExpense{}, err
	}
	if len(series) == 0 {
		return entity.RecurringExpense{}, fmt.Errorf("%w: recurring expense", domainerr.ErrNotFound)
	}
	return series[len(series)-1], nil
}
