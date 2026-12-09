package recurringexpense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// CreateRecurringExpense starts a recurring expense series; the tag rules tag it.
type CreateRecurringExpense struct {
	Accounts          repository.IBankAccountRepository
	Cards             repository.ICardRepository
	RecurringExpenses repository.IRecurringExpenseRepository
	Tagger            tagging.Tagger
	Tx                application.TxManager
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
	var tags []appdto.ItemTagDTO
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.RecurringExpenses.Create(ctx, expense); err != nil {
			return err
		}
		// The rules tag the new series, in the same transaction.
		if err := uc.Tagger.TagNew(ctx, userID, tagging.RecurringExpenseItem(expense)); err != nil {
			return err
		}
		var err error
		tags, err = uc.Tagger.LoadOne(ctx, userID, valueobject.TaggedRecurringExpense, expense.SeriesID)
		return err
	})
	if err != nil {
		return dto.RecurringExpenseDTO{}, err
	}
	return toRecurringExpenseDTO(expense, tags), nil
}
