package user

import (
	"context"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// UpdateMe changes the authenticated user's profile.
type UpdateMe struct {
	Users repository.IUserRepository
	Tx    application.TxManager
}

// Execute applies the non-nil fields of in and returns the updated user.
func (uc UpdateMe) Execute(ctx context.Context, in dto.UpdateMeRequestDTO) (dto.UserDTO, error) {
	id, err := actor.Require(ctx)
	if err != nil {
		return dto.UserDTO{}, err
	}

	var updated dto.UserDTO
	err = uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		user, err := findActiveUser(ctx, uc.Users, id)
		if err != nil {
			return err
		}
		if in.Name != nil {
			if err := user.Rename(*in.Name); err != nil {
				return err
			}
		}
		updated = toUserDTO(user)
		return uc.Users.Update(ctx, user)
	})
	return updated, err
}
