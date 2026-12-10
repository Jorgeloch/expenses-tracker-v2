package repository

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// IRefreshTokenRepository persists refresh tokens (ADR 0031).
//
// Unlike the other repositories its methods aren't scoped to a user: the caller is
// unauthenticated and the hash of the secret is the capability that identifies the row (the
// same documented exception as IUserRepository.FindByEmail).
type IRefreshTokenRepository interface {
	// Create stores a new token.
	Create(ctx context.Context, token entity.RefreshToken) error
	// FindByHashForUpdate returns the token with that hash and locks it until the transaction
	// ends, so two concurrent refreshes of one token are serialized. It also finds revoked,
	// used and soft-deleted tokens (reuse detection needs them). Returns
	// domainerr.ErrNotFound for an unknown hash.
	FindByHashForUpdate(ctx context.Context, hash string) (entity.RefreshToken, error)
	// Update saves the used and revoked marks of the token.
	Update(ctx context.Context, token entity.RefreshToken) error
	// RevokeFamily revokes at now every token of the family not revoked yet.
	RevokeFamily(ctx context.Context, familyID valueobject.ID, now time.Time) error
}
