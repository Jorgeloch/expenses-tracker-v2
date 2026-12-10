package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetIncomeSeries returns every segment of the series an income belongs to, oldest first:
// the history of a recurring income's changes.
type GetIncomeSeries struct {
	Incomes repository.IIncomeRepository
}

// Execute takes the ID of any segment of the series.
func (uc GetIncomeSeries) Execute(ctx context.Context, id string) ([]dto.IncomeDTO, error) {
	userID, income, err := findIncome(ctx, uc.Incomes, id)
	if err != nil {
		return nil, err
	}
	series, err := uc.Incomes.ListBySeries(ctx, userID, income.SeriesID)
	if err != nil {
		return nil, err
	}
	return toIncomeDTOs(series), nil
}
