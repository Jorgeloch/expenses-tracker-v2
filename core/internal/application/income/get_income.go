package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetIncome returns one income (or one segment of a series).
type GetIncome struct {
	Incomes repository.IIncomeRepository
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's income.
func (uc GetIncome) Execute(ctx context.Context, id string) (dto.IncomeDTO, error) {
	_, income, err := findIncome(ctx, uc.Incomes, id)
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	return toIncomeDTO(income), nil
}
