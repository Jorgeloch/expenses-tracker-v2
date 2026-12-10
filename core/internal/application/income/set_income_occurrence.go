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

// SetIncomeOccurrence changes one occurrence of a recurring income (a different amount,
// or skipped) without touching the rule. Setting it again replaces the previous override.
type SetIncomeOccurrence struct {
	Incomes   repository.IIncomeRepository
	Overrides repository.IOccurrenceOverrideRepository
}

// Execute returns a validation error when the date isn't an occurrence of the income.
func (uc SetIncomeOccurrence) Execute(ctx context.Context, in dto.SetIncomeOccurrenceRequestDTO) error {
	date, err := valueobject.ParseDate(in.Date)
	if err != nil {
		return err
	}
	amount, err := application.ParseOptionalMoney(in.Amount)
	if err != nil {
		return err
	}
	_, income, err := findIncome(ctx, uc.Incomes, in.ID)
	if err != nil {
		return err
	}
	if !income.IsRecurring {
		return domainerr.Validation("only a recurring income has occurrences; edit the income instead")
	}
	override, err := entity.NewOccurrenceOverride(entity.OverrideOfIncome, income.ID, *income.Recurrence, date, amount, in.Skipped)
	if err != nil {
		return err
	}
	return uc.Overrides.Save(ctx, override)
}
