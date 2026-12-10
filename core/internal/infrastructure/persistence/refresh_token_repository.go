package persistence

import (
	"context"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// refreshTokenModel maps the refresh_tokens table.
type refreshTokenModel struct {
	ID              uuidValue `gorm:"type:uuid;primaryKey"`
	UserID          uuidValue `gorm:"type:uuid"`
	FamilyID        uuidValue `gorm:"type:uuid"`
	TokenHash       string
	ExpiresAt       time.Time
	FamilyExpiresAt time.Time
	UsedAt          *time.Time
	RevokedAt       *time.Time
	AuditModel
}

func (refreshTokenModel) TableName() string { return "refresh_tokens" }

func newRefreshTokenModel(t entity.RefreshToken) refreshTokenModel {
	return refreshTokenModel{
		ID: t.ID.Value, UserID: t.UserID.Value, FamilyID: t.FamilyID.Value, TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt, FamilyExpiresAt: t.FamilyExpiresAt, UsedAt: t.UsedAt, RevokedAt: t.RevokedAt,
	}
}

func (m refreshTokenModel) toEntity() entity.RefreshToken {
	return entity.RefreshToken{
		ID: valueobject.IDFromUUID(m.ID), UserID: valueobject.IDFromUUID(m.UserID), FamilyID: valueobject.IDFromUUID(m.FamilyID),
		TokenHash: m.TokenHash, ExpiresAt: m.ExpiresAt.UTC(), FamilyExpiresAt: m.FamilyExpiresAt.UTC(),
		UsedAt: utcPtr(m.UsedAt), RevokedAt: utcPtr(m.RevokedAt),
	}
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// RefreshTokenRepository implements repository.IRefreshTokenRepository. It isn't scoped to a
// user (the hash of the secret is the capability) and reads soft-deleted rows too, because
// presenting the token of an erased account must be recognized as a reuse, not as unknown.
type RefreshTokenRepository struct {
	DB *gorm.DB
}

const refreshTokenResource = "refresh token"

// Create implements repository.IRefreshTokenRepository.
func (r RefreshTokenRepository) Create(ctx context.Context, t entity.RefreshToken) error {
	m := newRefreshTokenModel(t)
	return mapError(conn(ctx, r.DB).Create(&m).Error, refreshTokenResource, "refresh token already exists")
}

// FindByHashForUpdate implements repository.IRefreshTokenRepository.
func (r RefreshTokenRepository) FindByHashForUpdate(ctx context.Context, hash string) (entity.RefreshToken, error) {
	var m refreshTokenModel
	err := conn(ctx, r.DB).Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&m, "token_hash = ?", hash).Error
	if err != nil {
		return entity.RefreshToken{}, mapError(err, refreshTokenResource, "")
	}
	return m.toEntity(), nil
}

// Update implements repository.IRefreshTokenRepository.
func (r RefreshTokenRepository) Update(ctx context.Context, t entity.RefreshToken) error {
	res := conn(ctx, r.DB).Unscoped().Model(&refreshTokenModel{}).Where("id = ?", t.ID.Value).
		Updates(map[string]any{"used_at": t.UsedAt, "revoked_at": t.RevokedAt})
	return expectOne(res.RowsAffected, res.Error, refreshTokenResource)
}

// RevokeFamily implements repository.IRefreshTokenRepository.
func (r RefreshTokenRepository) RevokeFamily(ctx context.Context, familyID valueobject.ID, now time.Time) error {
	return conn(ctx, r.DB).Unscoped().Model(&refreshTokenModel{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID.Value).
		Updates(map[string]any{"revoked_at": now.UTC()}).Error
}
