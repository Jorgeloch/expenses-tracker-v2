package expense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListExpenses returns the user's expenses, newest purchase first.
type ListExpenses struct {
	Expenses repository.IExpenseRepository
}

// Execute filters by purchase date and bank account when given.
func (uc ListExpenses) Execute(ctx context.Context, in dto.ListExpensesRequestDTO) ([]dto.ExpenseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return nil, err
	}
	var filter repository.ExpenseFilter
	if filter.From, err = application.ParseOptionalDate(in.From); err != nil {
		return nil, err
	}
	if filter.To, err = application.ParseOptionalDate(in.To); err != nil {
		return nil, err
	}
	if filter.From != nil && filter.To != nil && filter.To.Before(*filter.From) {
		return nil, domainerr.Validation("to must not be before from")
	}
	if in.BankAccountID != "" {
		// An unknown account simply matches nothing.
		if filter.BankAccountID, err = application.ParseOptionalResourceID(&in.BankAccountID, "bank account"); err != nil {
			return []dto.ExpenseDTO{}, nil
		}
	}

	expenses, err := uc.Expenses.ListByUser(ctx, userID, filter)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ExpenseDTO, len(expenses))
	for i, e := range expenses {
		out[i] = toExpenseDTO(e.Expense, e.Installments)
	}
	return out, nil
}
