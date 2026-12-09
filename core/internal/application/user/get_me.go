package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// GetMe returns the authenticated user.
type GetMe struct {
	Users repository.IUserRepository
}

// Execute returns domainerr.ErrUnauthorized if the user no longer exists (e.g. it was
// deleted while the token was still valid).
func (uc GetMe) Execute(ctx context.Context) (dto.UserDTO, error) {
	id, err := actor.Require(ctx)
	if err != nil {
		return dto.UserDTO{}, err
	}
	user, err := findActiveUser(ctx, uc.Users, id)
	if err != nil {
		return dto.UserDTO{}, err
	}
	return toUserDTO(user), nil
}
