package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/authsession"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// LoginUser checks the credentials and starts a session: an access token and a refresh token.
type LoginUser struct {
	Users    repository.IUserRepository
	Hasher   application.PasswordHasher
	Sessions authsession.Issuer
	// DummyHash is compared when the email is unknown, so a missing account takes about as
	// long as a wrong password and response times don't reveal which emails exist.
	DummyHash string
	// EmailAttempts limits the failed logins per email (ADR 0034). Nil means no limit.
	EmailAttempts application.AttemptLimiter
}

// emailLimitPrefix namespaces the keys of EmailAttempts.
const emailLimitPrefix = "login-email:"

// Execute returns ErrInvalidCredentials when the email or the password is wrong.
func (uc LoginUser) Execute(ctx context.Context, in dto.LoginUserRequestDTO) (dto.LoginUserResponseDTO, error) {
	email := entity.NormalizeEmail(in.Email)
	// The attempt is taken before anything else (atomically, so a burst can't slip past the
	// limit) and a blocked email costs no hashing. It answers the same for unknown emails (no
	// account oracle). Only failures stay counted: success and internal errors give it back.
	key := emailLimitPrefix + email
	if uc.EmailAttempts != nil {
		if retryAfter, allowed := uc.EmailAttempts.Take(key); !allowed {
			return dto.LoginUserResponseDTO{}, domainerr.TooManyRequests(retryAfter)
		}
	}

	user, err := uc.Users.FindByEmail(ctx, email)
	if errors.Is(err, domainerr.ErrNotFound) {
		uc.Hasher.Matches(uc.DummyHash, in.Password)
		return dto.LoginUserResponseDTO{}, ErrInvalidCredentials
	}
	if err != nil {
		uc.release(key)
		return dto.LoginUserResponseDTO{}, err
	}
	if !uc.Hasher.Matches(user.PasswordHash, in.Password) {
		return dto.LoginUserResponseDTO{}, ErrInvalidCredentials
	}
	uc.release(key)

	session, err := uc.Sessions.Start(ctx, user.ID)
	if err != nil {
		return dto.LoginUserResponseDTO{}, fmt.Errorf("starting session: %w", err)
	}
	return dto.LoginUserResponseDTO{
		User: toUserDTO(user), Token: session.Token, ExpiresAt: session.ExpiresAt,
		RefreshToken: session.RefreshToken, RefreshExpiresAt: session.RefreshExpiresAt,
	}, nil
}

// release gives back the attempt taken for key (a no-op without a limiter).
func (uc LoginUser) release(key string) {
	if uc.EmailAttempts != nil {
		uc.EmailAttempts.Release(key)
	}
}
