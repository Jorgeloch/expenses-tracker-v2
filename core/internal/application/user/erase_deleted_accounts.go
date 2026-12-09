package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// EraseDeletedAccounts runs the erasure again on every account soft-deleted before a
// cutoff: the backfill for accounts closed before the erasure existed, and the safety net
// for rows a request inserted while its account was being erased. Idempotent. Operator
// command (cmd/accounts), one account per transaction.
type EraseDeletedAccounts struct {
	AccountData repository.IAccountDataRepository
	Tx          application.TxManager
}

// Execute erases the accounts, stopping at the first error; the response counts the ones
// done so far.
func (uc EraseDeletedAccounts) Execute(ctx context.Context, in dto.EraseDeletedAccountsRequestDTO) (dto.EraseDeletedAccountsResponseDTO, error) {
	var out dto.EraseDeletedAccountsResponseDTO
	ids, err := uc.AccountData.ListDeletedUsers(ctx, in.Before)
	if err != nil {
		return out, err
	}
	for _, id := range ids {
		err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
			return uc.AccountData.Erase(ctx, id)
		})
		if err != nil {
			return out, err
		}
		out.Erased++
	}
	return out, nil
}
