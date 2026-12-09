package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// StopRecurringExpense ends a series on a date (inclusive). Past occurrences are kept.
type StopRecurringExpense struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Tagger            tagging.Tagger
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
		userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, in.ID)
		if err != nil {
			return err
		}
		if err := expense.Stop(end); err != nil {
			return err
		}
		if err := uc.RecurringExpenses.Update(ctx, expense); err != nil {
			return err
		}
		tags, err := uc.Tagger.LoadOne(ctx, userID, valueobject.TaggedRecurringExpense, expense.SeriesID)
		result = toRecurringExpenseDTO(expense, tags)
		return err
	})
	return result, err
}
