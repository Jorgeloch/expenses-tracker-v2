package expense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// DeleteExpense soft-deletes an expense, its installments and its tags.
type DeleteExpense struct {
	Expenses repository.IExpenseRepository
	Tagger   tagging.Tagger
	Tx       application.TxManager
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's expense.
func (uc DeleteExpense) Execute(ctx context.Context, id string) error {
	userID, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	expenseID, err := application.ParseResourceID(id, "expense")
	if err != nil {
		return err
	}
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.Expenses.SoftDelete(ctx, userID, expenseID); err != nil {
			return err
		}
		return uc.Tagger.Remove(ctx, userID, valueobject.TaggedExpense, expenseID)
	})
}
