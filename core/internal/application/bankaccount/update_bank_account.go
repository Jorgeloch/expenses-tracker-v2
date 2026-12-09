package bankaccount

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// UpdateBankAccount changes an account's nickname and bill days.
//
// Installments already generated keep their competence; new expenses use the new days.
type UpdateBankAccount struct {
	Accounts repository.IBankAccountRepository
	Tx       application.TxManager
}

// Execute applies the non-nil fields and returns the updated account.
func (uc UpdateBankAccount) Execute(ctx context.Context, in dto.UpdateBankAccountRequestDTO) (dto.BankAccountDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	accountID, err := application.ParseResourceID(in.ID, "bank account")
	if err != nil {
		return dto.BankAccountDTO{}, err
	}

	var updated entity.BankAccount
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		account, err := uc.Accounts.FindByID(ctx, userID, accountID)
		if err != nil {
			return err
		}
		if err := account.Change(entity.BankAccountChanges{Nickname: in.Nickname, ClosingDay: in.ClosingDay, DueDay: in.DueDay}); err != nil {
			return err
		}
		updated = account
		return uc.Accounts.Update(ctx, account)
	})
	if err != nil {
		return dto.BankAccountDTO{}, err
	}
	return toBankAccountDTO(updated), nil
}
