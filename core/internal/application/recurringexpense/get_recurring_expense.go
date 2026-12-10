package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetRecurringExpense returns one segment of a recurring expense series.
type GetRecurringExpense struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Tagger            tagging.Tagger
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's expense.
func (uc GetRecurringExpense) Execute(ctx context.Context, id string) (dto.RecurringExpenseDTO, error) {
	userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, id)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	tags, err := uc.Tagger.LoadOne(ctx, userID, valueobject.TaggedRecurringExpense, expense.SeriesID)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	return toRecurringExpenseDTO(expense, tags), nil
}
