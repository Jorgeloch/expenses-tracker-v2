package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetRecurringExpenseSeries returns every segment of the series, oldest first.
type GetRecurringExpenseSeries struct {
	RecurringExpenses repository.IRecurringExpenseRepository
}

// Execute takes the ID of any segment of the series.
func (uc GetRecurringExpenseSeries) Execute(ctx context.Context, id string) ([]dto.RecurringExpenseDTO, error) {
	userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, id)
	if err != nil {
		return nil, err
	}
	series, err := uc.RecurringExpenses.ListBySeries(ctx, userID, expense.SeriesID)
	if err != nil {
		return nil, err
	}
	return toRecurringExpenseDTOs(series), nil
}
