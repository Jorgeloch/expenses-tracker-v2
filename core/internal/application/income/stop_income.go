package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// StopIncome ends a recurring income on a date (inclusive). Past occurrences are kept.
type StopIncome struct {
	Incomes repository.IIncomeRepository
	Tx      application.TxManager
}

// Execute returns the stopped income.
func (uc StopIncome) Execute(ctx context.Context, in dto.StopIncomeRequestDTO) (dto.IncomeDTO, error) {
	end, err := valueobject.ParseDate(in.End)
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	var result dto.IncomeDTO
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		_, income, err := findIncome(ctx, uc.Incomes, in.ID)
		if err != nil {
			return err
		}
		if err := income.Stop(end); err != nil {
			return err
		}
		result = toIncomeDTO(income)
		return uc.Incomes.Update(ctx, income)
	})
	return result, err
}
