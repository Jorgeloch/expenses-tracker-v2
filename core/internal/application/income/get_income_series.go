package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetIncomeSeries returns every segment of the series an income belongs to, oldest first:
// the history of a recurring income's changes.
type GetIncomeSeries struct {
	Incomes repository.IIncomeRepository
	Tagger  tagging.Tagger
}

// Execute takes the ID of any segment of the series.
func (uc GetIncomeSeries) Execute(ctx context.Context, in dto.GetIncomeSeriesRequestDTO) (appdto.PageDTO[dto.IncomeDTO], error) {
	var none appdto.PageDTO[dto.IncomeDTO]
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	userID, income, err := findIncome(ctx, uc.Incomes, in.ID)
	if err != nil {
		return none, err
	}
	series, err := uc.Incomes.ListBySeries(ctx, userID, income.SeriesID)
	if err != nil {
		return none, err
	}
	tags, err := uc.Tagger.Load(ctx, userID, valueobject.TaggedIncome, []valueobject.ID{income.SeriesID})
	if err != nil {
		return none, err
	}
	return application.SlicePage(toIncomeDTOs(series, tags), page), nil
}
