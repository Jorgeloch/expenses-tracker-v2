package user

import (
	"context"
	"errors"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
)

// LogoutUser ends a session: it revokes every refresh token of the family the presented one
// belongs to. It is idempotent and answers the same for unknown or already revoked tokens,
// so it can't be used to probe tokens.
type LogoutUser struct {
	Refresh application.RefreshTokens
	Tokens  repository.IRefreshTokenRepository
	Tx      application.TxManager
	// Clock is nil in production (time.Now); tests set it.
	Clock application.Clock
}

// Execute revokes the session of the refresh token. An unknown token is not an error.
func (uc LogoutUser) Execute(ctx context.Context, in dto.LogoutUserRequestDTO) error {
	hash := uc.Refresh.Hash(in.RefreshToken)
	return uc.Tx.WithinTx(ctx, func(ctx context.Context) error {
		token, err := uc.Tokens.FindByHashForUpdate(ctx, hash)
		if errors.Is(err, domainerr.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		ctx = actor.WithUser(ctx, token.UserID)
		return uc.Tokens.RevokeFamily(ctx, token.FamilyID, uc.Clock.Now())
	})
}
