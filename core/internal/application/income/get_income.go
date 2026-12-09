package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetIncome returns one income (or one segment of a series).
type GetIncome struct {
	Incomes repository.IIncomeRepository
	Tagger  tagging.Tagger
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's income.
func (uc GetIncome) Execute(ctx context.Context, id string) (dto.IncomeDTO, error) {
	userID, income, err := findIncome(ctx, uc.Incomes, id)
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	tags, err := uc.Tagger.LoadOne(ctx, userID, valueobject.TaggedIncome, income.SeriesID)
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	return toIncomeDTO(income, tags), nil
}
