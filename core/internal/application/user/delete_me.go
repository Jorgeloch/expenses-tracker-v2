package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// DeleteMe closes the authenticated user's account (LGPD right to erasure).
//
// In one transaction it anonymizes the personal data and soft-deletes the user. Later
// phases extend this to soft-delete the user's bank accounts, expenses, incomes and tags,
// which are kept for the legal retention period.
type DeleteMe struct {
	Users repository.IUserRepository
	Tx    application.TxManager
}

// Execute anonymizes and soft-deletes the user.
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
		user.Anonymize()
		if err := uc.Users.Update(ctx, user); err != nil {
			return err
		}
		return uc.Users.SoftDelete(ctx, id)
	})
}
