package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// UpdateRecurringExpense changes a recurring expense, in place (only before the series
// starts) or from a date on (series split, moving later overrides to the new segment);
// see income.UpdateIncome.
type UpdateRecurringExpense struct {
	Accounts          repository.IBankAccountRepository
	Cards             repository.ICardRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Overrides         repository.IOccurrenceOverrideRepository
	Tx                application.TxManager
	Clock             application.Clock
}

// Execute returns the changed expense: the same one, or the new segment after a split.
func (uc UpdateRecurringExpense) Execute(ctx context.Context, in dto.UpdateRecurringExpenseRequestDTO) (dto.RecurringExpenseDTO, error) {
	splitAt, err := application.ParseOptionalDate(in.From)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}

	var result entity.RecurringExpense
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, in.ID)
		if err != nil {
			return err
		}
		changes, err := uc.parseChanges(ctx, userID, in)
		if err != nil {
			return err
		}
		if splitAt == nil {
			result, err = uc.changeInPlace(ctx, expense, changes)
			return err
		}
		ended, next, err := expense.SplitAt(*splitAt, changes)
		if err != nil {
			return err
		}
		if err := uc.RecurringExpenses.Update(ctx, ended); err != nil {
			return err
		}
		if err := uc.RecurringExpenses.Create(ctx, next); err != nil {
			return err
		}
		result = next
		return uc.Overrides.Move(ctx, entity.OverrideOfRecurringExpense, expense.ID, next.ID, *splitAt)
	})
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	return toRecurringExpenseDTO(result), nil
}

func (uc UpdateRecurringExpense) changeInPlace(ctx context.Context, e entity.RecurringExpense, changes entity.RecurringExpenseChanges) (entity.RecurringExpense, error) {
	if !e.Recurrence.Start.After(uc.Clock.Today()) {
		return entity.RecurringExpense{}, domainerr.Validation("this series has already started: send from=YYYY-MM-DD to change it from a date on")
	}
	if e.ID != e.SeriesID && changes.Recurrence != nil && changes.Recurrence.Start.Before(e.Recurrence.Start) {
		return entity.RecurringExpense{}, domainerr.Validation("this segment can't start before %s", valueobject.FormatDate(e.Recurrence.Start))
	}
	if err := e.Change(changes); err != nil {
		return entity.RecurringExpense{}, err
	}
	return e, uc.RecurringExpenses.Update(ctx, e)
}

func (uc UpdateRecurringExpense) parseChanges(ctx context.Context, userID valueobject.ID, in dto.UpdateRecurringExpenseRequestDTO) (entity.RecurringExpenseChanges, error) {
	changes := entity.RecurringExpenseChanges{Description: in.Description}
	var err error
	if changes.Amount, err = application.ParseOptionalMoney(in.Amount); err != nil {
		return entity.RecurringExpenseChanges{}, err
	}
	if in.Recurrence != nil {
		rule, err := application.ParseRecurrence(*in.Recurrence)
		if err != nil {
			return entity.RecurringExpenseChanges{}, err
		}
		changes.Recurrence = &rule
	}
	if in.BankAccountID != nil {
		charge, err := loadCharge(ctx, uc.Accounts, uc.Cards, userID, in.BankAccountID, in.CardID)
		if err != nil {
			return entity.RecurringExpenseChanges{}, err
		}
		changes.Charge = &charge
	} else if in.CardID != nil {
		return entity.RecurringExpenseChanges{}, domainerr.Validation("cardId needs the card's bankAccountId")
	}
	return changes, nil
}
