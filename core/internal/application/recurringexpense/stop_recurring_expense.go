package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// StopRecurringExpense ends a series on a date (inclusive). Past occurrences are kept.
type StopRecurringExpense struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Tx                application.TxManager
}

// Execute returns the stopped segment.
func (uc StopRecurringExpense) Execute(ctx context.Context, in dto.StopRecurringExpenseRequestDTO) (dto.RecurringExpenseDTO, error) {
	end, err := valueobject.ParseDate(in.End)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	var result dto.RecurringExpenseDTO
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		_, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, in.ID)
		if err != nil {
			return err
		}
		if err := expense.Stop(end); err != nil {
			return err
		}
		result = toRecurringExpenseDTO(expense)
		return uc.RecurringExpenses.Update(ctx, expense)
	})
	return result, err
}
