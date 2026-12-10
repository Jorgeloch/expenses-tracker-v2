package expense

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/service"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// CreateExpense records a manual expense. Credit expenses get their installments in the
// same transaction, starting on the bill the purchase date falls in.
type CreateExpense struct {
	Accounts repository.IBankAccountRepository
	Cards    repository.ICardRepository
	Expenses repository.IExpenseRepository
	Tx       application.TxManager
}

// Execute validates the input and stores the expense with its installments.
func (uc CreateExpense) Execute(ctx context.Context, in dto.CreateExpenseRequestDTO) (dto.ExpenseDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	details, method, err := parseDetails(in)
	if err != nil {
		return dto.ExpenseDTO{}, err
	}

	var (
		created      entity.Expense
		installments []entity.Installment
	)
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if method == valueobject.Cash {
			if in.BankAccountID != nil || in.CardID != nil || in.Installments != nil {
				return domainerr.Validation("a cash expense has no bank account, card or installments")
			}
			if created, err = entity.NewCashExpense(userID, details); err != nil {
				return err
			}
			return uc.Expenses.Create(ctx, created, nil)
		}

		account, card, err := uc.loadCharge(ctx, userID, in)
		if err != nil {
			return err
		}
		count := 1
		if in.Installments != nil {
			count = *in.Installments
		}
		if created, err = entity.NewCreditExpense(account, card, details, count); err != nil {
			return err
		}
		if installments, err = service.GenerateInstallments(created, account); err != nil {
			return err
		}
		return uc.Expenses.Create(ctx, created, installments)
	})
	if err != nil {
		return dto.ExpenseDTO{}, err
	}
	return toExpenseDTO(created, installments), nil
}

// loadCharge loads the user's account (required) and card (optional) of a credit expense.
func (uc CreateExpense) loadCharge(ctx context.Context, userID valueobject.ID, in dto.CreateExpenseRequestDTO) (entity.BankAccount, *entity.Card, error) {
	if in.BankAccountID == nil || *in.BankAccountID == "" {
		return entity.BankAccount{}, nil, domainerr.Validation("a credit expense needs bankAccountId")
	}
	accountID, err := application.ParseResourceID(*in.BankAccountID, "bank account")
	if err != nil {
		return entity.BankAccount{}, nil, err
	}
	account, err := uc.Accounts.FindByID(ctx, userID, accountID)
	if err != nil {
		return entity.BankAccount{}, nil, err
	}
	cardID, err := application.ParseOptionalResourceID(in.CardID, "card")
	if err != nil || cardID == nil {
		return account, nil, err
	}
	card, err := uc.Cards.FindByID(ctx, userID, *cardID)
	if err != nil {
		return entity.BankAccount{}, nil, err
	}
	return account, &card, nil
}

func parseDetails(in dto.CreateExpenseRequestDTO) (entity.ExpenseDetails, valueobject.PaymentMethod, error) {
	method, err := valueobject.ParsePaymentMethod(in.Method)
	if err != nil {
		return entity.ExpenseDetails{}, "", err
	}
	amount, err := valueobject.ParseMoney(in.Amount)
	if err != nil {
		return entity.ExpenseDetails{}, "", err
	}
	date, err := valueobject.ParseDate(in.Date)
	if err != nil {
		return entity.ExpenseDetails{}, "", err
	}
	kind := valueobject.Purchase
	if in.Kind != "" {
		if kind, err = valueobject.ParseExpenseKind(in.Kind); err != nil {
			return entity.ExpenseDetails{}, "", err
		}
	}
	return entity.ExpenseDetails{Description: in.Description, Amount: amount, Kind: kind, Date: date}, method, nil
}
