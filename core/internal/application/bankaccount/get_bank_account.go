package bankaccount

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetBankAccount returns one of the user's bank accounts.
type GetBankAccount struct {
	Accounts repository.IBankAccountRepository
}

// Execute returns domainerr.ErrNotFound for an unknown ID or another user's account.
func (uc GetBankAccount) Execute(ctx context.Context, id string) (dto.BankAccountDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	accountID, err := application.ParseResourceID(id, "bank account")
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	account, err := uc.Accounts.FindByID(ctx, userID, accountID)
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	return toBankAccountDTO(account), nil
}
