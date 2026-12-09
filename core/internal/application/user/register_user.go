package user

import (
	"context"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// RegisterUser creates a user account and returns an access token for it.
type RegisterUser struct {
	Users  repository.IUserRepository
	Hasher application.PasswordHasher
	Tokens application.TokenIssuer
	Tx     application.TxManager
}

// Execute validates the input, hashes the password and stores the new user.
// Returns domainerr.ErrConflict if the email is already registered.
func (uc RegisterUser) Execute(ctx context.Context, in dto.RegisterUserRequestDTO) (dto.RegisterUserResponseDTO, error) {
	if err := validatePassword(in.Password); err != nil {
		return dto.RegisterUserResponseDTO{}, err
	}
	hash, err := uc.Hasher.Hash(in.Password)
	if err != nil {
		return dto.RegisterUserResponseDTO{}, fmt.Errorf("hashing password: %w", err)
	}

	user, err := entity.NewUser(in.Name, in.Email, hash)
	if err != nil {
		return dto.RegisterUserResponseDTO{}, err
	}

	// The new user is the actor of their own registration, so created_by points to them.
	ctx = actor.WithUser(ctx, user.ID)
	if err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		return uc.Users.Create(ctx, user)
	}); err != nil {
		return dto.RegisterUserResponseDTO{}, err
	}

	token, err := uc.Tokens.Issue(user.ID)
	if err != nil {
		return dto.RegisterUserResponseDTO{}, fmt.Errorf("issuing token: %w", err)
	}
	return dto.RegisterUserResponseDTO{User: toUserDTO(user), Token: token}, nil
}
