package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// PurgeDeletedAccounts hard-deletes every row of the accounts soft-deleted before a cutoff
// the operator gives. It is the only hard delete in the system (ADR 0024). Operator command
// (cmd/accounts), one account per transaction.
type PurgeDeletedAccounts struct {
	AccountData repository.IAccountDataRepository
	Tx          application.TxManager
}

// Execute purges the accounts, stopping at the first error; the response counts the ones
// done so far.
func (uc PurgeDeletedAccounts) Execute(ctx context.Context, in dto.PurgeDeletedAccountsRequestDTO) (dto.PurgeDeletedAccountsResponseDTO, error) {
	var out dto.PurgeDeletedAccountsResponseDTO
	ids, err := uc.AccountData.ListDeletedUsers(ctx, in.Before)
	if err != nil {
		return out, err
	}
	for _, id := range ids {
		err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
			return uc.AccountData.Purge(ctx, id)
		})
		if err != nil {
			return out, err
		}
		out.Purged++
	}
	return out, nil
}
