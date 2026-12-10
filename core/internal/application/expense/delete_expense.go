package expense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteExpense soft-deletes an expense and its installments.
type DeleteExpense struct {
	Expenses repository.IExpenseRepository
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
		return uc.Expenses.SoftDelete(ctx, userID, expenseID)
	})
}
