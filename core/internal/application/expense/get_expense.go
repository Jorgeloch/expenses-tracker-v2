package expense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// GetExpense returns one of the user's expenses with its installments and tags.
type GetExpense struct {
	Expenses repository.IExpenseRepository
	Tagger   tagging.Tagger
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's expense.
func (uc GetExpense) Execute(ctx context.Context, id string) (dto.ExpenseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	expenseID, err := application.ParseResourceID(id, "expense")
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	e, err := uc.Expenses.FindByID(ctx, userID, expenseID)
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	tags, err := uc.Tagger.LoadOne(ctx, userID, valueobject.TaggedExpense, e.Expense.ID)
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	return toExpenseDTO(e.Expense, e.Installments, tags), nil
}
