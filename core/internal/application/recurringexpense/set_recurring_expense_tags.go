package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// SetRecurringExpenseTags replaces the tags of a recurring expense's series. Person tags
// can carry a share, measured against the series' latest amount. A tag left out is
// dismissed, so the rules won't add it back.
type SetRecurringExpenseTags struct {
	RecurringExpenses repository.IRecurringExpenseRepository
	Tagger            tagging.Tagger
	Tx                application.TxManager
}

// Execute takes the ID of any segment of the series and returns that segment.
func (uc SetRecurringExpenseTags) Execute(ctx context.Context, in appdto.SetItemTagsRequestDTO) (dto.RecurringExpenseDTO, error) {
	var out dto.RecurringExpenseDTO
	err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, expense, err := findRecurringExpense(ctx, uc.RecurringExpenses, in.ID)
		if err != nil {
			return err
		}
		if in.Tags == nil {
			return domainerr.Validation("tags must be provided (use [] to clear them)")
		}
		latest, err := latestSegment(ctx, uc.RecurringExpenses, userID, expense.SeriesID)
		if err != nil {
			return err
		}
		tags, err := uc.Tagger.Set(ctx, userID, tagging.RecurringExpenseItem(latest), in.Tags)
		if err != nil {
			return err
		}
		out = toRecurringExpenseDTO(expense, tags)
		return nil
	})
	return out, err
}
