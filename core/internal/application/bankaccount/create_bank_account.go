package bankaccount

import (
	"context"
	"errors"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// CreateBankAccount links the user to a bank from the supported list.
type CreateBankAccount struct {
	Accounts repository.IBankAccountRepository
	Banks    repository.IBankRepository
}

// Execute returns a validation error for an unknown bank code.
func (uc CreateBankAccount) Execute(ctx context.Context, in dto.CreateBankAccountRequestDTO) (dto.BankAccountDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	account, err := entity.NewBankAccount(userID, in.BankCode, in.Nickname, in.ClosingDay, in.DueDay)
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	if _, err := uc.Banks.FindByCode(ctx, account.BankCode); err != nil {
		if errors.Is(err, domainerr.ErrNotFound) {
			return dto.BankAccountDTO{}, domainerr.Validation("unknown bank %q", account.BankCode)
		}
		return dto.BankAccountDTO{}, err
	}
	if err := uc.Accounts.Create(ctx, account); err != nil {
		return dto.BankAccountDTO{}, err
	}
	return toBankAccountDTO(account), nil
}
