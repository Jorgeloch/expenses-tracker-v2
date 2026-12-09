package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteMe closes the authenticated user's account (LGPD right to erasure).
//
// In one transaction it erases everything the user owns (every row soft-deleted and its
// free text scrubbed), anonymizes the personal data and soft-deletes the user. The token
// stops working at once (CheckActiveUser). Nothing can be recovered; the soft-deleted
// numbers are removed for good by the operator's purge (ADR 0024).
type DeleteMe struct {
	Users       repository.IUserRepository
	AccountData repository.IAccountDataRepository
	Tx          application.TxManager
}

// Execute erases the account's data, then anonymizes and soft-deletes the user.
func (uc DeleteMe) Execute(ctx context.Context) error {
	id, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		user, err := findActiveUser(ctx, uc.Users, id)
		if err != nil {
			return err
		}
		if err := uc.AccountData.Erase(ctx, id); err != nil {
			return err
		}
		user.Anonymize()
		if err := uc.Users.Update(ctx, user); err != nil {
			return err
		}
		return uc.Users.SoftDelete(ctx, id)
	})
}
