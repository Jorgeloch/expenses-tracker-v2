package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetRecurringExpense returns one segment of a recurring expense series.
type GetRecurringExpense struct {
	RecurringExpenses repository.IRecurringExpenseRepository
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's expense.
func (uc GetRecurringExpense) Execute(ctx context.Context, id string) (dto.RecurringExpenseDTO, error) {
	_, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, id)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	return toRecurringExpenseDTO(expense), nil
}
