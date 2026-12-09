package user

import (
	"context"
	"errors"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// findActiveUser maps "user not found" to ErrUnauthorized: a valid token for a deleted
// account must not be able to do anything.
func findActiveUser(ctx context.Context, users repository.IUserRepository, id valueobject.ID) (entity.User, error) {
	user, err := users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, domainerr.ErrNotFound) {
			return entity.User{}, domainerr.ErrUnauthorized
		}
		return entity.User{}, err
	}
	return user, nil
}
