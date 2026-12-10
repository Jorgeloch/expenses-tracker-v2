package entity

import (
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// RefreshToken is one link of a session's chain of refresh tokens (ADR 0031). Only the hash
// of the opaque secret is kept. Each login starts a family; every refresh marks the used
// token and issues a successor in the same family, which never outlives the family's
// absolute expiry.
type RefreshToken struct {
	ID       valueobject.ID
	UserID   valueobject.ID
	FamilyID valueobject.ID
	// TokenHash is the SHA-256 of the secret, hex encoded.
	TokenHash string
	// ExpiresAt is the earlier of the idle expiry and FamilyExpiresAt.
	ExpiresAt time.Time
	// FamilyExpiresAt is the absolute end of the session (login + the maximum lifetime).
	FamilyExpiresAt time.Time
	// UsedAt is set when the token was exchanged for its successor.
	UsedAt *time.Time
	// RevokedAt is set when the session was ended (logout, reuse detection, erasure).
	RevokedAt *time.Time
}

// NewRefreshToken builds the token issued at now for a family: it expires idleTTL later,
// but never after familyExpiresAt.
func NewRefreshToken(userID, familyID valueobject.ID, tokenHash string, now time.Time, idleTTL time.Duration, familyExpiresAt time.Time) (RefreshToken, error) {
	switch {
	case tokenHash == "":
		return RefreshToken{}, domainerr.Validation("refresh token hash must be provided")
	case idleTTL <= 0:
		return RefreshToken{}, domainerr.Validation("refresh token idle lifetime must be positive")
	case !familyExpiresAt.After(now):
		return RefreshToken{}, domainerr.Validation("refresh token family has already expired")
	}
	id, err := valueobject.GenerateID()
	if err != nil {
		return RefreshToken{}, err
	}
	expiresAt := now.Add(idleTTL)
	if familyExpiresAt.Before(expiresAt) {
		expiresAt = familyExpiresAt
	}
	return RefreshToken{
		ID: id, UserID: userID, FamilyID: familyID, TokenHash: tokenHash,
		ExpiresAt: expiresAt.UTC(), FamilyExpiresAt: familyExpiresAt.UTC(),
	}, nil
}

// Usable reports whether the token can still be exchanged at now: not used, not revoked and
// not expired (expiry is exclusive).
func (t RefreshToken) Usable(now time.Time) bool {
	return !t.WasPresented() && now.Before(t.ExpiresAt)
}

// WasPresented reports whether the token was already used or revoked, so presenting it again
// is a reuse and must end the session.
func (t RefreshToken) WasPresented() bool {
	return t.UsedAt != nil || t.RevokedAt != nil
}

// MarkUsed records that the token was exchanged for its successor.
func (t *RefreshToken) MarkUsed(now time.Time) {
	at := now.UTC()
	t.UsedAt = &at
}

// Revoke records that the session was ended.
func (t *RefreshToken) Revoke(now time.Time) {
	at := now.UTC()
	t.RevokedAt = &at
}
