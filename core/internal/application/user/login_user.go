package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// LoginUser checks the credentials and returns an access token.
type LoginUser struct {
	Users  repository.IUserRepository
	Hasher application.PasswordHasher
	Tokens application.TokenIssuer
	// DummyHash is compared when the email is unknown, so a missing account takes about as
	// long as a wrong password and response times don't reveal which emails exist.
	DummyHash string
}

// Execute returns ErrInvalidCredentials when the email or the password is wrong.
func (uc LoginUser) Execute(ctx context.Context, in dto.LoginUserRequestDTO) (dto.LoginUserResponseDTO, error) {
	user, err := uc.Users.FindByEmail(ctx, entity.NormalizeEmail(in.Email))
	if errors.Is(err, domainerr.ErrNotFound) {
		uc.Hasher.Matches(uc.DummyHash, in.Password)
		return dto.LoginUserResponseDTO{}, ErrInvalidCredentials
	}
	if err != nil {
		return dto.LoginUserResponseDTO{}, err
	}
	if !uc.Hasher.Matches(user.PasswordHash, in.Password) {
		return dto.LoginUserResponseDTO{}, ErrInvalidCredentials
	}

	token, err := uc.Tokens.Issue(user.ID)
	if err != nil {
		return dto.LoginUserResponseDTO{}, fmt.Errorf("issuing token: %w", err)
	}
	return dto.LoginUserResponseDTO{User: toUserDTO(user), Token: token}, nil
}
