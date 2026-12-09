package income

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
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
	Tagger    tagging.Tagger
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

	var (
		result entity.Income
		tags   []appdto.ItemTagDTO
	)
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, income, err := findIncome(ctx, uc.Incomes, in.ID)
		if err != nil {
			return err
		}
		// The tags belong to the series, so editing never runs the rules; a new amount
		// must still fit the series' person shares, checked before anything is written.
		check := func(candidate entity.Income, split bool) error {
			return uc.checkShares(ctx, userID, candidate, split, changes)
		}
		if splitAt == nil {
			result, err = uc.changeInPlace(ctx, income, changes, check)
		} else {
			result, err = uc.split(ctx, income, changes, *splitAt, check)
		}
		if err != nil {
			return err
		}
		tags, err = uc.Tagger.LoadOne(ctx, userID, valueobject.TaggedIncome, result.SeriesID)
		return err
	})
	if err != nil {
		return dto.IncomeDTO{}, err
	}
	return toIncomeDTO(result, tags), nil
}

// checkShares re-validates the series' tags against the candidate's amount when the amount
// changes and the candidate is (or becomes) the latest segment.
func (uc UpdateIncome) checkShares(ctx context.Context, userID valueobject.ID, candidate entity.Income, split bool, changes entity.IncomeChanges) error {
	if changes.Amount == nil {
		return nil
	}
	if !split {
		latest, err := latestSegment(ctx, uc.Incomes, userID, candidate.SeriesID)
		if err != nil {
			return err
		}
		if latest.ID != candidate.ID {
			return nil
		}
	}
	return uc.Tagger.Validate(ctx, userID, tagging.IncomeItem(candidate))
}

func (uc UpdateIncome) split(ctx context.Context, income entity.Income, changes entity.IncomeChanges, from time.Time, check func(entity.Income, bool) error) (entity.Income, error) {
	ended, next, err := income.SplitAt(from, changes)
	if err != nil {
		return entity.Income{}, err
	}
	// Stricter than needed (the new segment is the series' latest only if nothing follows
	// it) but harmless, so it is always checked.
	if err := check(next, true); err != nil {
		return entity.Income{}, err
	}
	if err := uc.Incomes.Update(ctx, ended); err != nil {
		return entity.Income{}, err
	}
	if err := uc.Incomes.Create(ctx, next); err != nil {
		return entity.Income{}, err
	}
	return next, uc.Overrides.Move(ctx, entity.OverrideOfIncome, income.ID, next.ID, from)
}

func (uc UpdateIncome) changeInPlace(ctx context.Context, income entity.Income, changes entity.IncomeChanges, check func(entity.Income, bool) error) (entity.Income, error) {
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
	if err := check(income, false); err != nil {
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
