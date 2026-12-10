package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// CreateRecurringExpense starts a recurring expense series.
type CreateRecurringExpense struct {
	Accounts          repository.IBankAccountRepository
	Cards             repository.ICardRepository
	RecurringExpenses repository.IRecurringExpenseRepository
}

// Execute validates the rule and the charge, and stores the first segment.
func (uc CreateRecurringExpense) Execute(ctx context.Context, in dto.CreateRecurringExpenseRequestDTO) (dto.RecurringExpenseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	amount, err := valueobject.ParseMoney(in.Amount)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	rule, err := application.ParseRecurrence(in.Recurrence)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	charge, err := loadCharge(ctx, uc.Accounts, uc.Cards, userID, in.BankAccountID, in.CardID)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	expense, err := entity.NewRecurringExpense(userID, in.Description, amount, rule, charge)
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	if err := uc.RecurringExpenses.Create(ctx, expense); err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	return toRecurringExpenseDTO(expense), nil
}
