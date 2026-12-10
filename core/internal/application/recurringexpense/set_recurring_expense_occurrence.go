package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// SetRecurringExpenseOccurrence changes one occurrence (a different amount, or skipped)
// without touching the rule. Setting it again replaces the previous override.
type SetRecurringExpenseOccurrence struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
}

// Execute returns a validation error when the date isn't an occurrence of the expense.
func (uc SetRecurringExpenseOccurrence) Execute(ctx context.Context, in dto.SetRecurringExpenseOccurrenceRequestDTO) error {
	date, err := valueobject.ParseDate(in.Date)
	if err != nil {
		return err
	}
	amount, err := application.ParseOptionalMoney(in.Amount)
	if err != nil {
		return err
	}
	_, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, in.ID)
	if err != nil {
		return err
	}
	override, err := entity.NewOccurrenceOverride(entity.OverrideOfRecurringExpense, expense.ID, expense.Recurrence, date, amount, in.Skipped)
	if err != nil {
		return err
	}
	return uc.Overrides.Save(ctx, override)
}
