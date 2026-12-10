package user

import (
	"context"
	"errors"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/authsession"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// RefreshSession exchanges a refresh token for a new session (ADR 0031). The presented
// token is spent and its successor stays in the same family.
type RefreshSession struct {
	Users    repository.IUserRepository
	Refresh  application.RefreshTokens
	Tokens   repository.IRefreshTokenRepository
	Sessions authsession.Issuer
	Tx       application.TxManager
	// Clock is nil in production (time.Now); tests set it.
	Clock application.Clock
}

// errReuse aborts (and rolls back) the refresh transaction of a token that was already
// presented, so the family can be revoked in a transaction that commits.
var errReuse = errors.New("refresh token reused")

// Execute returns ErrInvalidRefreshToken whenever the token can't be used. Presenting a token
// that was already used or revoked revokes its whole family first.
func (uc RefreshSession) Execute(ctx context.Context, in dto.RefreshSessionRequestDTO) (dto.RefreshSessionResponseDTO, error) {
	hash := uc.Refresh.Hash(in.RefreshToken)
	var reused entity.RefreshToken
	var session appdto.SessionDTO

	err := uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		token, err := uc.Tokens.FindByHashForUpdate(ctx, hash)
		if errors.Is(err, domainerr.ErrNotFound) {
			return ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}
		if token.WasPresented() {
			reused = token
			return errReuse
		}
		if !token.Usable(uc.Clock.Now()) {
			return ErrInvalidRefreshToken
		}
		if _, err := findActiveUser(ctx, uc.Users, token.UserID); err != nil {
			if errors.Is(err, domainerr.ErrUnauthorized) {
				return ErrInvalidRefreshToken
			}
			return err
		}
		session, err = uc.Sessions.Rotate(ctx, token)
		return err
	})

	switch {
	case errors.Is(err, errReuse):
		// A token that was already used is in the wrong hands (or two clients share it): end
		// the session. The failed transaction rolled back, so this is a transaction of its own.
		revoke := actor.WithUser(ctx, reused.UserID)
		if err := uc.Tx.WithinTx(revoke, func(ctx context.Context) error {
			return uc.Tokens.RevokeFamily(ctx, reused.FamilyID, uc.Clock.Now())
		}); err != nil {
			return dto.RefreshSessionResponseDTO{}, err
		}
		return dto.RefreshSessionResponseDTO{}, ErrInvalidRefreshToken
	case err != nil:
		return dto.RefreshSessionResponseDTO{}, err
	}
	return toRefreshSessionDTO(session), nil
}
