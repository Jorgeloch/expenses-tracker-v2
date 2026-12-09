package expense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// SetExpenseTags replaces the tags of an expense. Person tags can carry a share of the
// expense's amount; a tag left out is dismissed, so the rules won't add it back.
type SetExpenseTags struct {
	Expenses repository.IExpenseRepository
	Tagger   tagging.Tagger
	Tx       application.TxManager
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's expense, and a
// validation error when `tags` is missing or the tags don't fit the expense.
func (uc SetExpenseTags) Execute(ctx context.Context, in appdto.SetItemTagsRequestDTO) (dto.ExpenseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	id, err := application.ParseResourceID(in.ID, "expense")
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	var out dto.ExpenseDTO
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		e, err := uc.Expenses.FindByID(ctx, userID, id)
		if err != nil {
			return err
		}
		if in.Tags == nil {
			return domainerr.Validation("tags must be provided (use [] to clear them)")
		}
		tags, err := uc.Tagger.Set(ctx, userID, tagging.ExpenseItem(e.Expense), in.Tags)
		if err != nil {
			return err
		}
		out = toExpenseDTO(e.Expense, e.Installments, tags)
		return nil
	})
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	return out, nil
}
