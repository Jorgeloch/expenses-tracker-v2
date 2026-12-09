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
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// ListExpenses returns the user's expenses, newest purchase first.
type ListExpenses struct {
	Expenses repository.IExpenseRepository
	Tagger   tagging.Tagger
}

// Execute filters by purchase date, bank account and tags when given. The tags of the
// page are loaded in bulk.
func (uc ListExpenses) Execute(ctx context.Context, in dto.ListExpensesRequestDTO) (appdto.PageDTO[dto.ExpenseDTO], error) {
	var none appdto.PageDTO[dto.ExpenseDTO]
	userID, err := actor.Require(ctx)
	if err != nil {
		return none, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return none, err
	}
	var filter repository.ExpenseFilter
	if filter.From, err = application.ParseOptionalDate(in.From); err != nil {
		return none, err
	}
	if filter.To, err = application.ParseOptionalDate(in.To); err != nil {
		return none, err
	}
	if filter.From != nil && filter.To != nil && filter.To.Before(*filter.From) {
		return none, domainerr.Validation("to must not be before from")
	}
	if in.BankAccountID != "" {
		// An unknown account simply matches nothing.
		if filter.BankAccountID, err = application.ParseOptionalResourceID(&in.BankAccountID, "bank account"); err != nil {
			return application.ToPageDTO([]dto.ExpenseDTO{}, page, 0), nil
		}
	}

	if filter.Tags, err = tagging.ParseFilter(in.TagFilterRequestDTO); err != nil {
		return none, err
	}

	expenses, err := uc.Expenses.ListByUser(ctx, userID, filter, page.Repository())
	if err != nil {
		return none, err
	}
	ids := make([]valueobject.ID, len(expenses.Items))
	for i, e := range expenses.Items {
		ids[i] = e.Expense.ID
	}
	tags, err := uc.Tagger.Load(ctx, userID, valueobject.TaggedExpense, ids)
	if err != nil {
		return none, err
	}
	return application.MapPage(expenses, page, func(e repository.ExpenseWithInstallments) dto.ExpenseDTO {
		return toExpenseDTO(e.Expense, e.Installments, tags[e.Expense.ID])
	}), nil
}
