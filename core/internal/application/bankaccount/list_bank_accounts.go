package bankaccount

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListBankAccounts returns the user's bank accounts.
type ListBankAccounts struct {
	Accounts repository.IBankAccountRepository
}

// Execute lists the accounts, oldest first.
func (uc ListBankAccounts) Execute(ctx context.Context) ([]dto.BankAccountDTO, error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return nil, err
	}
	accounts, err := uc.Accounts.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.BankAccountDTO, len(accounts))
	for i, a := range accounts {
		out[i] = toBankAccountDTO(a)
	}
	return out, nil
}
