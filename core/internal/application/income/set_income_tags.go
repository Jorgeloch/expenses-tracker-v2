package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// SetIncomeTags replaces the tags of an income's series. Incomes carry no shares, so a
// share is refused. A tag left out is dismissed, so the rules won't add it back.
type SetIncomeTags struct {
	Incomes repository.IIncomeRepository
	Tagger  tagging.Tagger
	Tx      application.TxManager
}

// Execute takes the ID of any segment of the series and returns that segment.
func (uc SetIncomeTags) Execute(ctx context.Context, in appdto.SetItemTagsRequestDTO) (dto.IncomeDTO, error) {
	var out dto.IncomeDTO
	err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, income, err := findIncome(ctx, uc.Incomes, in.ID)
		if err != nil {
			return err
		}
		if in.Tags == nil {
			return domainerr.Validation("tags must be provided (use [] to clear them)")
		}
		latest, err := latestSegment(ctx, uc.Incomes, userID, income.SeriesID)
		if err != nil {
			return err
		}
		tags, err := uc.Tagger.Set(ctx, userID, tagging.IncomeItem(latest), in.Tags)
		if err != nil {
			return err
		}
		out = toIncomeDTO(income, tags)
		return nil
	})
	return out, err
}
