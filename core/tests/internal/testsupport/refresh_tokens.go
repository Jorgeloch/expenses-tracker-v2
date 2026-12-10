package testsupport

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

// InMemoryRefreshTokens implements repository.IRefreshTokenRepository. Like the real table
// it keeps revoked and used rows, and finds them by hash even after a soft delete.
type InMemoryRefreshTokens struct{ Table[entity.RefreshToken] }

// Create implements repository.IRefreshTokenRepository.
func (r *InMemoryRefreshTokens) Create(ctx context.Context, t entity.RefreshToken) error {
	for _, o := range r.all() {
		if o.TokenHash == t.TokenHash {
			return fmt.Errorf("duplicate refresh token hash")
		}
	}
	r.insert(ctx, t)
	return nil
}

// FindByHashForUpdate implements repository.IRefreshTokenRepository.
func (r *InMemoryRefreshTokens) FindByHashForUpdate(_ context.Context, hash string) (entity.RefreshToken, error) {
	for _, t := range r.all() {
		if t.TokenHash == hash {
			return t, nil
		}
	}
	return entity.RefreshToken{}, notFound("refresh token")
}

// Update implements repository.IRefreshTokenRepository.
func (r *InMemoryRefreshTokens) Update(_ context.Context, t entity.RefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.Rows {
		if row.Value.ID == t.ID {
			row.Value.UsedAt, row.Value.RevokedAt = t.UsedAt, t.RevokedAt
			return nil
		}
	}
	return notFound("refresh token")
}

// RevokeFamily implements repository.IRefreshTokenRepository.
func (r *InMemoryRefreshTokens) RevokeFamily(_ context.Context, familyID valueobject.ID, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.Rows {
		if row.Value.FamilyID == familyID && row.Value.RevokedAt == nil {
			at := now
			row.Value.RevokedAt = &at
		}
	}
	return nil
}

// revokeAndSoftDelete mimics the erasure: every token of the user is revoked and soft-deleted.
func (r *InMemoryRefreshTokens) revokeAndSoftDelete(ctx context.Context, userID valueobject.ID) {
	now := time.Now().UTC()
	r.replace(func(t entity.RefreshToken) bool { return t.UserID == userID }, func(t *entity.RefreshToken) {
		if t.RevokedAt == nil {
			t.RevokedAt = &now
		}
	})
	r.softDelete(ctx, func(t entity.RefreshToken) bool { return t.UserID == userID })
}

// OfUser returns every token of the user, in creation order, for assertions.
func (r *InMemoryRefreshTokens) OfUser(id valueobject.ID) []entity.RefreshToken {
	var out []entity.RefreshToken
	for _, t := range r.all() {
		if t.UserID == id {
			out = append(out, t)
		}
	}
	return out
}

// CreatedBy returns the audit created_by of the token with that ID.
func (r *InMemoryRefreshTokens) CreatedBy(id valueobject.ID) valueobject.ID {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.Rows {
		if row.Value.ID == id {
			return row.CreatedBy
		}
	}
	return valueobject.ID{}
}

// SequentialRefreshTokens is a deterministic application.RefreshTokens: secrets are
// "refresh-1", "refresh-2", … and the hash of a secret is "hash:" + secret.
type SequentialRefreshTokens struct {
	mu sync.Mutex
	n  int
}

// New implements application.RefreshTokens.
func (s *SequentialRefreshTokens) New() (string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	plain := fmt.Sprintf("refresh-%d", s.n)
	return plain, s.Hash(plain), nil
}

// Hash implements application.RefreshTokens.
func (*SequentialRefreshTokens) Hash(plain string) string { return "hash:" + plain }
