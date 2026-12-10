package authsession

import (
	"context"
	"fmt"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// Issuer creates sessions. A login starts a new family of refresh tokens (Start); each
// refresh retires the presented token and issues its successor in the same family (Rotate).
type Issuer struct {
	Tokens  application.TokenIssuer
	Refresh application.RefreshTokens
	Repo    repository.IRefreshTokenRepository
	// Clock is nil in production (time.Now); tests set it.
	Clock application.Clock
	// AccessTTL is the lifetime of the access token (it must match the one Tokens uses).
	AccessTTL time.Duration
	// IdleTTL is how long a refresh token lives after it is issued.
	IdleTTL time.Duration
	// MaxTTL is the absolute lifetime of a family, counted from the login.
	MaxTTL time.Duration
}

// Start opens a session for the user: a new family, its first refresh token and an access
// token.
func (i Issuer) Start(ctx context.Context, userID valueobject.ID) (dto.SessionDTO, error) {
	familyID, err := valueobject.GenerateID()
	if err != nil {
		return dto.SessionDTO{}, err
	}
	now := i.Clock.Now()
	return i.issue(ctx, userID, familyID, now, now.Add(i.MaxTTL))
}

// Rotate retires the presented token (marking it used) and issues the successor in its
// family, which expires no later than the family itself. The caller has checked that the
// token is usable and the account active.
func (i Issuer) Rotate(ctx context.Context, current entity.RefreshToken) (dto.SessionDTO, error) {
	ctx = actor.WithUser(ctx, current.UserID)
	now := i.Clock.Now()
	current.MarkUsed(now)
	if err := i.Repo.Update(ctx, current); err != nil {
		return dto.SessionDTO{}, fmt.Errorf("marking the refresh token used: %w", err)
	}
	return i.issue(ctx, current.UserID, current.FamilyID, now, current.FamilyExpiresAt)
}

func (i Issuer) issue(ctx context.Context, userID, familyID valueobject.ID, now, familyExpiresAt time.Time) (dto.SessionDTO, error) {
	// The user is the actor of their own session, also on the unauthenticated routes.
	ctx = actor.WithUser(ctx, userID)

	access, err := i.Tokens.Issue(userID)
	if err != nil {
		return dto.SessionDTO{}, fmt.Errorf("issuing token: %w", err)
	}
	plain, hash, err := i.Refresh.New()
	if err != nil {
		return dto.SessionDTO{}, err
	}
	token, err := entity.NewRefreshToken(userID, familyID, hash, now, i.IdleTTL, familyExpiresAt)
	if err != nil {
		return dto.SessionDTO{}, err
	}
	if err := i.Repo.Create(ctx, token); err != nil {
		return dto.SessionDTO{}, fmt.Errorf("storing the refresh token: %w", err)
	}
	return dto.SessionDTO{
		Token:            access,
		ExpiresAt:        now.Add(i.AccessTTL).UTC().Truncate(time.Second), // like the JWT's exp
		RefreshToken:     plain,
		RefreshExpiresAt: token.ExpiresAt,
	}, nil
}
