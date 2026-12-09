package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetRecurringExpenseSeries returns every segment of the series, oldest first.
type GetRecurringExpenseSeries struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Tagger            tagging.Tagger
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
	tags, err := uc.Tagger.Load(ctx, userID, valueobject.TaggedRecurringExpense, []valueobject.ID{expense.SeriesID})
	if err != nil {
		return none, err
	}
	return application.SlicePage(toRecurringExpenseDTOs(series, tags), page), nil
}
