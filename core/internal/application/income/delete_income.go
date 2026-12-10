package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// DeleteIncome soft-deletes an income; for a recurring one, the whole series (every
// segment, their overrides and the series' tags). To end a series but keep its past, use StopIncome.
type DeleteIncome struct {
	Incomes   repository.IIncomeRepository
	Overrides repository.IOccurrenceOverrideRepository
	Tagger    tagging.Tagger
	Tx        application.TxManager
}

// Execute takes the ID of the income or of any segment of the series.
func (uc DeleteIncome) Execute(ctx context.Context, id string) error {
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, income, err := findIncome(ctx, uc.Incomes, id)
		if err != nil {
			return err
		}
		series, err := uc.Incomes.ListBySeries(ctx, userID, income.SeriesID)
		if err != nil {
			return err
		}
		ids := make([]valueobject.ID, len(series))
		for i, s := range series {
			ids[i] = s.ID
		}
		if err := uc.Overrides.DeleteByParents(ctx, entity.OverrideOfIncome, ids); err != nil {
			return err
		}
		if err := uc.Incomes.SoftDeleteSeries(ctx, userID, income.SeriesID); err != nil {
			return err
		}
		return uc.Tagger.Remove(ctx, userID, valueobject.TaggedIncome, income.SeriesID)
	})
}
