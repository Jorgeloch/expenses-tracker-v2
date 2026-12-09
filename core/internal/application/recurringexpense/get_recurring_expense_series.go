package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetRecurringExpenseSeries returns every segment of the series, oldest first.
type GetRecurringExpenseSeries struct {
	RecurringExpenses repository.IRecurringExpenseRepository
}

// Execute takes the ID of any segment of the series.
func (uc GetRecurringExpenseSeries) Execute(ctx context.Context, in dto.GetRecurringExpenseSeriesRequestDTO) (appdto.PageDTO[dto.RecurringExpenseDTO], error) {
	var none appdto.PageDTO[dto.RecurringExpenseDTO]
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, in.ID)
	if err != nil {
		return none, err
	}
	series, err := uc.RecurringExpenses.ListBySeries(ctx, userID, expense.SeriesID)
	if err != nil {
		return none, err
	}
	return application.SlicePage(toRecurringExpenseDTOs(series), page), nil
}
