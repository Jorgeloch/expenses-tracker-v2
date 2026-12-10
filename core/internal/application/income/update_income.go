package income

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// UpdateIncome changes an income, in place or from a date on (series split).
//
// In place is only allowed while nothing has happened yet (a standalone income, or a series
// whose first occurrence is in the future), so past occurrences never change silently.
// From a date on, in one transaction: the current segment ends the day before, a new
// segment of the same series starts with the changes, and the overrides dated on or after
// the split move to the new segment.
type UpdateIncome struct {
	Incomes   repository.IIncomeRepository
	Overrides repository.IOccurrenceOverrideRepository
	Tx        application.TxManager
	Clock     application.Clock
}

// Execute returns the changed income: the same one, or the new segment after a split.
func (uc UpdateIncome) Execute(ctx context.Context, in dto.UpdateIncomeRequestDTO) (dto.IncomeDTO, error) {
	changes, err := parseChanges(in)
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	splitAt, err := application.ParseOptionalDate(in.From)
	if err != nil {
		return dto.IncomeDTO{}, err
	}

	var result entity.Income
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		_, income, err := findIncome(ctx, uc.Incomes, in.ID)
		if err != nil {
			return err
		}
		if splitAt == nil {
			result, err = uc.changeInPlace(ctx, income, changes)
			return err
		}
		ended, next, err := income.SplitAt(*splitAt, changes)
		if err != nil {
			return err
		}
		if err := uc.Incomes.Update(ctx, ended); err != nil {
			return err
		}
		if err := uc.Incomes.Create(ctx, next); err != nil {
			return err
		}
		result = next
		return uc.Overrides.Move(ctx, entity.OverrideOfIncome, income.ID, next.ID, *splitAt)
	})
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	return toIncomeDTO(result), nil
}

func (uc UpdateIncome) changeInPlace(ctx context.Context, income entity.Income, changes entity.IncomeChanges) (entity.Income, error) {
	if income.IsRecurring {
		if !income.Recurrence.Start.After(uc.Clock.Today()) {
			return entity.Income{}, domainerr.Validation("this series has already started: send from=YYYY-MM-DD to change it from a date on")
		}
		// A later segment can't move back over the previous one.
		if income.ID != income.SeriesID && changes.Recurrence != nil && changes.Recurrence.Start.Before(income.Recurrence.Start) {
			return entity.Income{}, domainerr.Validation("this segment can't start before %s", valueobject.FormatDate(income.Recurrence.Start))
		}
	}
	if err := income.Change(changes); err != nil {
		return entity.Income{}, err
	}
	return income, uc.Incomes.Update(ctx, income)
}

func parseChanges(in dto.UpdateIncomeRequestDTO) (entity.IncomeChanges, error) {
	changes := entity.IncomeChanges{Description: in.Description}
	var err error
	if changes.Amount, err = application.ParseOptionalMoney(in.Amount); err != nil {
		return entity.IncomeChanges{}, err
	}
	if in.Date != nil {
		if changes.Date, err = application.ParseOptionalDate(*in.Date); err != nil {
			return entity.IncomeChanges{}, err
		}
	}
	if in.Recurrence != nil {
		rule, err := application.ParseRecurrence(*in.Recurrence)
		if err != nil {
			return entity.IncomeChanges{}, err
		}
		changes.Recurrence = &rule
	}
	return changes, nil
}
