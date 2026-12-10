package income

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

// findIncome loads the acting user's income by its ID as given in the request.
func findIncome(ctx context.Context, incomes repository.IIncomeRepository, id string) (valueobject.ID, entity.Income, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return valueobject.ID{}, entity.Income{}, err
	}
	incomeID, err := application.ParseResourceID(id, "income")
	if err != nil {
		return valueobject.ID{}, entity.Income{}, err
	}
	income, err := incomes.FindByID(ctx, userID, incomeID)
	return userID, income, err
}

// latestSegment returns the newest segment of the series: its amount is what the series'
// tags (person shares) are measured against.
func latestSegment(ctx context.Context, incomes repository.IIncomeRepository, userID, seriesID valueobject.ID) (entity.Income, error) {
	series, err := incomes.ListBySeries(ctx, userID, seriesID)
	if err != nil {
		return entity.Income{}, err
	}
	if len(series) == 0 {
		return entity.Income{}, fmt.Errorf("%w: income", domainerr.ErrNotFound)
	}
	return series[len(series)-1], nil
}
