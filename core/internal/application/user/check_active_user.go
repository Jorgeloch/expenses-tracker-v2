package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// CheckActiveUser tells whether the authenticated user's account still exists. The auth
// middleware runs it on every request, so a token of a deleted account stops working at
// once (ADR 0025). It returns domainerr.ErrUnauthorized when the account is gone.
type CheckActiveUser struct {
	Users repository.IUserRepository
}

// Execute checks the acting user.
func (uc CheckActiveUser) Execute(ctx context.Context) error {
	id, err := actor.Require(ctx)
	if err != nil {
		return err
	}
	_, err = findActiveUser(ctx, uc.Users, id)
	return err
}
