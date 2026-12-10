package bankaccount

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// ListBankAccounts returns the user's bank accounts.
type ListBankAccounts struct {
	Accounts repository.IBankAccountRepository
}

// Execute lists a page of the accounts, oldest first.
func (uc ListBankAccounts) Execute(ctx context.Context, in dto.ListBankAccountsRequestDTO) (appdto.PageDTO[dto.BankAccountDTO], error) {
	userID, err := actor.Require(ctx)
	if err != nil {
		return appdto.PageDTO[dto.BankAccountDTO]{}, err
	}
	page, err := application.ParsePage(in.PageRequestDTO)
	if err != nil {
		return appdto.PageDTO[dto.BankAccountDTO]{}, err
	}
	accounts, err := uc.Accounts.ListByUser(ctx, userID, page.Repository())
	if err != nil {
		return appdto.PageDTO[dto.BankAccountDTO]{}, err
	}
	return application.MapPage(accounts, page, toBankAccountDTO), nil
}
